package service

import (
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/common/config"
	"lumini-hub/common/database"
	"lumini-hub/common/dbversion"
	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// AuthService gerencia a autenticação de usuários
type AuthService struct {
	db  *gorm.DB
	cfg *config.Config
}

// NewAuthService cria um novo serviço de autenticação
func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
	return &AuthService{
		db:  db,
		cfg: cfg,
	}
}

// ErrInvalidCredentials é a única resposta do login para usuário inexistente e senha errada: quem erra não
// descobre quais nomes de usuário existem.
var ErrInvalidCredentials = errors.New("usuário ou senha inválidos")

var (
	dummyHashOnce sync.Once
	dummyHash     string
)

// dummyPasswordHash é um hash bcrypt de custo normal, usado quando o usuário não existe para que o login gaste
// o mesmo tempo de uma senha errada de verdade (sem isso, a demora denuncia se o usuário existe).
func dummyPasswordHash() string {
	dummyHashOnce.Do(func() { dummyHash, _ = utils.HashPassword("senha-que-ninguem-usa") })
	return dummyHash
}

// LoginResponse representa a resposta do login
type LoginResponse struct {
	User         domain.ApiUserDetail `json:"user"`
	AccessToken  string               `json:"access_token"`
	RefreshToken string               `json:"refresh_token"`
	ExpiresIn    int                  `json:"expires_in"`
}

// GetMenuItemsForUser monta a árvore de menu já filtrada pelas permissões do usuário
// (ADMIN vê a árvore completa, exceto o catálogo de Perfis e Permissões — ver
// domain.FilterMenuTreeForUser / utils.IsDeveloperOnlyPermission).
func (s *AuthService) GetMenuItemsForUser(user domain.User) ([]domain.ApiUserMenuItem, error) {
	menuItemRepo := repository.NewMenuItemRepository(s.db)
	flat, err := menuItemRepo.FindAllFlat()
	if err != nil {
		return nil, err
	}
	tree := domain.BuildMenuTree(flat)

	userPermissionCodes := make(map[string]bool, len(user.Permissions))
	for _, perm := range user.Permissions {
		userPermissionCodes[perm.Permission] = true
	}

	role := ""
	if user.Role != nil {
		role = user.Role.Name
	}
	return domain.FilterMenuTreeForUser(tree, userPermissionCodes, role), nil
}

// Motivos de uma falha de login, gravados na auditoria (a resposta da API não os diferencia).
const (
	LoginFailureInvalidPassword = "invalid_password"
	LoginFailureInactiveUser    = "inactive_user"
	LoginFailureUnknownUser     = "unknown_user"
)

// LoginFailure é a recusa de um login, com o que a auditoria precisa saber. A mensagem é a do erro
// original. UserID e Username são os da conta (nunca o que foi digitado) e ficam vazios quando ela
// não existe.
type LoginFailure struct {
	UserID   uint
	Username string
	Reason   string
	err      error
}

func (f *LoginFailure) Error() string { return f.err.Error() }

func (f *LoginFailure) Unwrap() error { return f.err }

// findUserForLogin busca o usuário pelo que foi digitado no login: o nome de usuário ou o e-mail (sem
// diferenciar maiúsculas). O nome de usuário vale primeiro: se o texto digitado for o username de uma conta e,
// ao mesmo tempo, o e-mail de outra, entra a do username.
func (s *AuthService) findUserForLogin(identifier string) (*domain.User, error) {
	identifier = strings.TrimSpace(identifier)

	for _, column := range []string{"username", "email"} {
		var user domain.User
		// HideQueryValues: o texto digitado (às vezes a senha, no campo errado) não vai para o log.
		err := database.HideQueryValues(s.db).Preload("Role").Preload("Role.Permissions").Preload("Permissions").
			Where("LOWER("+column+") = LOWER(?)", identifier).First(&user).Error
		if err == nil {
			return &user, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}
	return nil, gorm.ErrRecordNotFound
}

// Login autentica um usuário (pelo nome de usuário ou pelo e-mail) e retorna tokens JWT
func (s *AuthService) Login(username, password string) (*LoginResponse, error) {
	found, err := s.findUserForLogin(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.CheckPasswordHash(password, dummyPasswordHash())
			return nil, &LoginFailure{Reason: LoginFailureUnknownUser, err: ErrInvalidCredentials}
		}
		return nil, err
	}
	user := *found
	failure := func(reason string, err error) error {
		return &LoginFailure{UserID: user.ID, Username: user.Username, Reason: reason, err: err}
	}

	// Verifica se a senha informada corresponde ao hash armazenado
	if !utils.CheckPasswordHash(password, user.PasswordHash) {
		return nil, failure(LoginFailureInvalidPassword, ErrInvalidCredentials)
	}

	// Só quem acertou a senha fica sabendo que a conta está inativa: para os outros, é só "inválidos"
	if !user.IsActive {
		return nil, failure(LoginFailureInactiveUser, errors.New("usuário inativo"))
	}

	// Gerar tokens
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Username, user.RoleID, user.Role.Name, s.cfg)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Username, s.cfg)
	if err != nil {
		return nil, err
	}

	// Atualizar último login: só a coluna, sem regravar o usuário nem mexer em updated_at. A falha não impede entrar,
	// mas não achar mais a conta (excluída ou com o nome trocado durante o login) impede.
	now := time.Now()
	user.LastLogin = &now
	written := database.HideQueryValues(s.db).Model(&domain.User{}).Where("id = ? AND username = ?", user.ID, user.Username).
		UpdateColumn("last_login", now)
	if written.Error != nil {
		log.Printf("Login: não foi possível gravar o último acesso do usuário %d: %v", user.ID, written.Error)
	} else if written.RowsAffected == 0 {
		return nil, &LoginFailure{Reason: LoginFailureUnknownUser, err: ErrInvalidCredentials}
	}

	userDetail := domain.ApiUserDetailFromModel(user)
	if menuItems, err := s.GetMenuItemsForUser(user); err == nil {
		userDetail.MenuItems = menuItems
	}
	s.FillFavorites(&userDetail)
	if err := s.ResolveActiveCompany(&userDetail); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         userDetail,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int(s.cfg.JWT.AccessTokenExp.Minutes()),
	}, nil
}

// RefreshToken renova o token de acesso usando um token de refresh
func (s *AuthService) RefreshToken(refreshToken string) (*LoginResponse, error) {
	// Validar token de refresh
	claims, err := utils.ValidateToken(refreshToken, s.cfg)
	if err != nil {
		return nil, err
	}

	// Buscar usuário pelo Subject (username)
	var user domain.User
	result := s.db.Preload("Role").Preload("Role.Permissions").Preload("Permissions").Where("LOWER(username) = LOWER(?)", claims.Subject).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	// O nome de usuário de um excluído pode ser cadastrado de novo: a sessão antiga não vale para a conta nova.
	if claims.IssuedAt != nil && claims.IssuedAt.Before(user.CreatedAt.Truncate(time.Second)) {
		return nil, ErrInvalidCredentials
	}
	// Nem para uma conta antiga renomeada para o nome de um excluído depois da emissão da sessão dele. O IssuedAt não
	// tem fração de segundo: exclusão no mesmo segundo da emissão também recusa.
	if claims.IssuedAt != nil {
		var deletedSince int64
		if err := s.db.Unscoped().Model(&domain.User{}).
			Where("LOWER(username) = LOWER(?) AND deleted_at >= ?", claims.Subject, claims.IssuedAt.Time).
			Count(&deletedSince).Error; err != nil {
			return nil, err
		}
		if deletedSince > 0 {
			return nil, ErrInvalidCredentials
		}
	}

	// Verificar se o usuário está ativo
	if !user.IsActive {
		return nil, errors.New("usuário inativo")
	}

	// Gerar novo token de acesso
	newAccessToken, err := utils.GenerateAccessToken(user.ID, user.Username, user.RoleID, user.Role.Name, s.cfg)
	if err != nil {
		return nil, err
	}

	// Gerar novo token de refresh
	newRefreshToken, err := utils.GenerateRefreshToken(user.ID, user.Username, s.cfg)
	if err != nil {
		return nil, err
	}

	userDetail := domain.ApiUserDetailFromModel(user)
	if menuItems, err := s.GetMenuItemsForUser(user); err == nil {
		userDetail.MenuItems = menuItems
	}
	s.FillFavorites(&userDetail)
	if err := s.ResolveActiveCompany(&userDetail); err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         userDetail,
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int(s.cfg.JWT.AccessTokenExp.Minutes()),
	}, nil
}

// ResolveActiveCompany preenche ActiveCompanyID/ActiveCompanyName/
// RequiresCompanySelection/VisibleCompanies na resposta com o valor
// revalidado (nunca confiar cegamente no que está gravado em
// users.active_company_id — ver utils.ResolveActiveCompany). Chamado só nos
// pontos em que a resposta é sobre o PRÓPRIO usuário logado (login/refresh/
// me) — não faz sentido (nem vale o round-trip extra) pra quando um admin
// só está consultando o cadastro de outro usuário.
//
// VisibleCompanies/ActiveCompanyName vêm de utils.ResolveCompanyOptions, não
// de GET /companies — de propósito: saber em qual empresa o usuário está e
// trocar entre as que ele enxerga é identidade de sessão, não administração
// do cadastro, então não pode depender de companies.view (a maioria dos
// perfis operacionais nunca tem essa permission).
func (s *AuthService) ResolveActiveCompany(userDetail *domain.ApiUserDetail) error {
	activeID, requiresSelection, err := utils.ResolveActiveCompany(s.db, userDetail.ID, userDetail.ActiveCompanyID)
	if err != nil {
		return err
	}
	userDetail.ActiveCompanyID = activeID
	userDetail.RequiresCompanySelection = requiresSelection

	visibleIDs, unrestricted, err := utils.ResolveVisibleCompanyIDs(s.db, userDetail.ID)
	if err != nil {
		return err
	}
	options, err := utils.ResolveCompanyOptions(s.db, visibleIDs, unrestricted)
	if err != nil {
		return err
	}
	userDetail.VisibleCompanies = options

	if activeID != nil {
		for _, option := range options {
			if option.ID == *activeID {
				userDetail.ActiveCompanyName = option.Name
				break
			}
		}
	}

	return nil
}

// SetActiveCompany grava a empresa que o usuário está operando no momento
// (utils.SetActiveCompany valida que ele realmente a enxerga antes de
// gravar) e devolve o ApiUserDetail já atualizado, pronto pra resposta —
// mesma forma de login/refresh, pra o frontend poder trocar o contexto sem
// precisar dar reload na sessão inteira.
func (s *AuthService) SetActiveCompany(userID uint, companyID uint) (*domain.ApiUserDetail, error) {
	if err := utils.SetActiveCompany(s.db, userID, companyID); err != nil {
		return nil, err
	}

	var user domain.User
	if err := s.db.Preload("Role").Preload("Role.Permissions").Preload("Permissions").First(&user, userID).Error; err != nil {
		return nil, err
	}

	userDetail := domain.ApiUserDetailFromModel(user)
	if menuItems, err := s.GetMenuItemsForUser(user); err == nil {
		userDetail.MenuItems = menuItems
	}
	s.FillFavorites(&userDetail)
	if err := s.ResolveActiveCompany(&userDetail); err != nil {
		return nil, err
	}

	return &userDetail, nil
}

// GetUserByID busca um usuário pelo ID
func (s *AuthService) GetUserByID(userID uint) (*domain.User, error) {
	var user domain.User
	result := s.db.Preload("Role").Preload("Role.Permissions").Preload("Permissions").First(&user, userID)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// GetVersionInfo devolve a versão do sistema (a do código) e a versão do banco (a registrada
// em schema_versions, 0 se o banco ainda não tiver registro), além do ambiente (APP_ENV).
func (s *AuthService) GetVersionInfo() (*domain.ApiVersionInfo, error) {
	current, err := dbversion.Current(s.db)
	if err != nil {
		return nil, err
	}
	return &domain.ApiVersionInfo{
		SystemVersion:           dbversion.AppVersion,
		DatabaseVersion:         current,
		RequiredDatabaseVersion: dbversion.Required,
		Environment:             s.cfg.App.Env,
	}, nil
}

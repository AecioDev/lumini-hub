package service

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/api.auth/internal/validator"
	"lumini-hub/common/utils"
)

// ErrInviteNotAllowed: o convite só pode ser reenviado a um usuário ativo que ainda não entrou no sistema.
var ErrInviteNotAllowed = errors.New("o convite só pode ser reenviado a um usuário ativo que ainda não entrou no sistema")

// ErrUserHasLoggedIn: quem já entrou no sistema não é excluído, só desativado.
var ErrUserHasLoggedIn = errors.New("Este usuário já entrou no sistema e não pode ser excluído. Desative o cadastro.")

// UserMailer manda ao usuário os e-mails do cadastro (implementado por PasswordResetService): o convite, com o link
// para ele criar a senha, ou os dados de acesso de quem foi cadastrado com senha inicial. O envio é em segundo plano
// e a falha dele chega a onFailure. O erro devolvido pelo IssueInvite é o da geração do link, feita na hora.
type UserMailer interface {
	IssueInvite(user domain.User, invitedBy string, onFailure func(error)) error
	SendWelcome(user domain.User, password string, mustChangePassword bool, onFailure func(error))
}

// UserService gerencia operações relacionadas a usuários
type UserService struct {
	userRepo  repository.UserRepository
	roleRepo  repository.RoleRepository
	permRepo  repository.PermissionRepository
	mailer    UserMailer
	notifier  Notifier
	validator *validator.UserValidator
}

// NewUserService cria um novo serviço de usuários
func NewUserService(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	permRepo repository.PermissionRepository,
	mailer UserMailer,
	notifier Notifier,
) *UserService {
	return &UserService{
		userRepo:  userRepo,
		roleRepo:  roleRepo,
		permRepo:  permRepo,
		mailer:    mailer,
		notifier:  notifier,
		validator: validator.NewUserValidator(userRepo, roleRepo, permRepo),
	}
}

// GetUsers retorna uma lista paginada de usuários. Usuários do perfil DEVELOP
// ficam escondidos de qualquer requisitante que não seja ele mesmo DEVELOP
// (perfil "oculto no sistema" — ver utils.RoleDeveloper).
func (s *UserService) GetUsers(pagination *utils.Pagination, requesterRole string) (*domain.ApiUserListPaginated, error) {
	hideRoleName := ""
	if requesterRole != utils.RoleDeveloper {
		hideRoleName = utils.RoleDeveloper
	}

	users, err := s.userRepo.FindAll(pagination, hideRoleName)
	if err != nil {
		return nil, err
	}

	// Converter para DTOs
	userDTOs := make([]domain.ApiUser, 0, len(users))
	for _, user := range users {
		userDTOs = append(userDTOs, domain.ApiUserFromModel(user))
	}

	return &domain.ApiUserListPaginated{
		Users:      userDTOs,
		Pagination: utils.ApiPaginationFromModel(pagination),
	}, nil
}

// GetUsersByFilter é o GetUsers com os filtros do POST /users/filter (mesma regra de ocultar o DEVELOP).
func (s *UserService) GetUsersByFilter(filter domain.UserFilterRequest, requesterRole string) (*domain.ApiUserListPaginated, error) {
	hideRoleName := ""
	if requesterRole != utils.RoleDeveloper {
		hideRoleName = utils.RoleDeveloper
	}

	pagination := utils.PaginationFromFilter(filter.PageNo, filter.PageSize, filter.OrderByColumn, filter.IsAsc, "id")
	users, err := s.userRepo.FindByFilter(filter, &pagination, hideRoleName)
	if err != nil {
		return nil, err
	}

	userDTOs := make([]domain.ApiUser, 0, len(users))
	for _, user := range users {
		userDTOs = append(userDTOs, domain.ApiUserFromModel(user))
	}

	return &domain.ApiUserListPaginated{
		Users:      userDTOs,
		Pagination: utils.ApiPaginationFromModel(&pagination),
	}, nil
}

// GetUserByID busca um usuário pelo ID. Se o usuário encontrado for do
// perfil DEVELOP e quem está pedindo não for DEVELOP, trata como não
// encontrado (não revela nem a existência do usuário).
func (s *UserService) GetUserByID(id uint, requesterRole string) (*domain.ApiUserDetail, error) {
	user, err := s.userRepo.FindByIDWithRole(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, utils.ErrNotFound
	}
	if hidden, err := s.isHiddenFromRequester(user, requesterRole); err != nil {
		return nil, err
	} else if hidden {
		return nil, utils.ErrNotFound
	}

	// Converter para DTO
	userDetailDTO := domain.ApiUserDetailFromModel(*user)
	return &userDetailDTO, nil
}

// developerDisplayName é o que aparece no lugar do nome de um usuário DEVELOP para quem não é DEVELOP.
const developerDisplayName = "Suporte do sistema"

// GetUserNames devolve só o nome e a situação de quem fez algo (inclusive excluídos). O usuário DEVELOP
// aparece sem identificação, nem a de excluído, para quem não é DEVELOP.
func (s *UserService) GetUserNames(ids []uint, requesterRole string) ([]domain.ApiUserName, error) {
	records, err := s.userRepo.FindNamesByIDs(ids, utils.RoleDeveloper)
	if err != nil {
		return nil, err
	}
	names := make([]domain.ApiUserName, 0, len(records))
	for _, record := range records {
		item := domain.ApiUserName{ID: record.ID, Name: record.Name, Deleted: record.Deleted}
		if record.IsDeveloper && requesterRole != utils.RoleDeveloper {
			item.Name, item.Deleted = developerDisplayName, false
		}
		names = append(names, item)
	}
	return names, nil
}

// guardDeveloperRoleAssignment impede que alguém que não seja DEVELOP
// atribua o perfil DEVELOP (oculto) a um usuário, seja na criação ou ao
// trocar o perfil de um usuário existente. Mensagem de erro genérica de
// propósito — não revela nem o nome do perfil escondido.
func (s *UserService) guardDeveloperRoleAssignment(roleID uint, requesterRole string) error {
	if requesterRole == utils.RoleDeveloper || roleID == 0 {
		return nil
	}
	developerRole, err := s.roleRepo.FindByName(utils.RoleDeveloper)
	if err != nil {
		return err
	}
	if developerRole != nil && roleID == developerRole.ID {
		var errs validator.ValidationErrors
		errs.AddError("role_id", "perfil inválido")
		return errs
	}
	return nil
}

// isHiddenFromRequester indica se `user` deve ficar invisível pra quem tem o
// papel `requesterRole` — hoje só o caso do perfil DEVELOP, oculto de
// qualquer requisitante que não seja ele mesmo DEVELOP. Funciona mesmo se
// `user.Role` não estiver pré-carregado (compara por RoleID).
func (s *UserService) isHiddenFromRequester(user *domain.User, requesterRole string) (bool, error) {
	if requesterRole == utils.RoleDeveloper {
		return false, nil
	}
	developerRole, err := s.roleRepo.FindByName(utils.RoleDeveloper)
	if err != nil {
		return false, err
	}
	if developerRole == nil {
		return false, nil
	}
	return user.RoleID == developerRole.ID, nil
}

// hiddenRoleID devolve o ID do perfil que o requisitante não pode ver (0 se não houver). Serve para conferir o
// usuário dentro de uma transação sem abrir outra conexão.
func (s *UserService) hiddenRoleID(requesterRole string) (uint, error) {
	if requesterRole == utils.RoleDeveloper {
		return 0, nil
	}
	developerRole, err := s.roleRepo.FindByName(utils.RoleDeveloper)
	if err != nil || developerRole == nil {
		return 0, err
	}
	return developerRole.ID, nil
}

// lockVisibleUser trava o usuário na transação; inexistente, excluído ou oculto é utils.ErrNotFound.
func lockVisibleUser(tx repository.UserRepository, id, hiddenRole uint) (*domain.User, error) {
	user, err := tx.LockByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil || (hiddenRole != 0 && user.RoleID == hiddenRole) {
		return nil, utils.ErrNotFound
	}
	return user, nil
}

// unusablePasswordHash gera o hash de uma senha aleatória que ninguém conhece: o usuário convidado só entra
// depois de definir a própria senha pelo link do convite.
func unusablePasswordHash() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return utils.HashPassword(base64.RawURLEncoding.EncodeToString(raw))
}

// CreateUser cria um novo usuário e sempre manda um e-mail a ele, sem esperar o envio. Com SendInvite ele nasce sem
// senha utilizável e recebe o link para definir a sua; sem convite, recebe os dados de acesso (usuário e a senha
// provisória que quem cadastrou digitou). Falha no e-mail não desfaz o cadastro: quem cadastrou (requesterID) recebe
// uma notificação.
func (s *UserService) CreateUser(req domain.CreateUserRequest, requesterRole, requesterName string, requesterID uint) (*domain.ApiUser, error) {
	// Validar dados
	req.Normalize()
	if err := s.validator.ValidateForCreation(req); err != nil {
		return nil, err
	}
	if err := s.guardDeveloperRoleAssignment(req.RoleID, requesterRole); err != nil {
		return nil, err
	}

	// Hash da senha
	var passwordHash string
	var err error
	if req.SendInvite {
		passwordHash, err = unusablePasswordHash()
	} else {
		passwordHash, err = utils.HashPassword(req.Password)
	}
	if err != nil {
		return nil, err
	}

	// Criar usuário
	user := domain.User{
		Username:     req.Username,
		PasswordHash: passwordHash,
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		RoleID:       req.RoleID,
		IsActive:     true, // Por padrão, usuários são criados ativos
		CompanyID:    req.CompanyID,
		// Troca obrigatória só faz sentido sem convite: quem cadastra conhece a senha inicial.
		MustChangePassword: req.MustChangePassword && !req.SendInvite,
	}

	// A conferência de nome e e-mail em uso é refeita em fila, junto com a gravação (cadastros simultâneos).
	err = s.userRepo.Transaction(func(tx repository.UserRepository) error {
		if err := tx.LockIdentities(); err != nil {
			return err
		}
		var errs validator.ValidationErrors
		if err := validator.CheckNewIdentity(tx, req, &errs); err != nil {
			return err
		}
		if errs.HasErrors() {
			return errs
		}
		return tx.Create(&user)
	})
	if err != nil {
		return nil, err
	}

	// Copiar permissões do perfil (template) para o usuário
	role, err := s.roleRepo.FindByIDWithPermissions(req.RoleID)
	if err == nil && role != nil && len(role.Permissions) > 0 {
		var permIDs []uint
		for _, perm := range role.Permissions {
			permIDs = append(permIDs, perm.ID)
		}
		_ = s.userRepo.UpdatePermissions(&user, permIDs)
	}

	// Buscar usuário completo com relacionamentos
	completeUser, err := s.userRepo.FindByIDWithRole(user.ID)
	if err != nil {
		return nil, err
	}

	saved := *completeUser
	if req.SendInvite {
		if err := s.mailer.IssueInvite(saved, requesterName, s.emailFailureHandler(requesterID, saved, "")); err != nil {
			// O usuário já existe: o convite fica pendente e pode ser reenviado.
			log.Printf("Convite de usuário: não foi possível gerar o link do usuário %d: %v", saved.ID, err)
			s.notifyEmailFailure(requesterID, saved, "não foi possível gerar o convite")
		}
	} else {
		s.mailer.SendWelcome(saved, req.Password, user.MustChangePassword, s.emailFailureHandler(requesterID, saved, req.Password))
	}
	created := domain.ApiUserFromModel(saved)
	return &created, nil
}

// ResendInvite gera um novo link de convite (o anterior deixa de valer) e reenvia o e-mail em segundo plano. Só vale
// para quem nunca entrou no sistema. O erro do envio não volta aqui: vira notificação para quem pediu.
func (s *UserService) ResendInvite(id uint, requesterRole, requesterName string, requesterID uint) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return utils.ErrNotFound
	}
	if hidden, err := s.isHiddenFromRequester(user, requesterRole); err != nil {
		return err
	} else if hidden {
		return utils.ErrNotFound
	}
	if !user.IsActive {
		return ErrInviteNotAllowed
	}
	if user.LastLogin != nil {
		return ErrInviteNotAllowed
	}

	if err := s.mailer.IssueInvite(*user, requesterName, s.emailFailureHandler(requesterID, *user, "")); err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return err // excluído nesse meio tempo: não há o que avisar
		}
		// O erro pode ser do banco: o texto dele não vai para a notificação.
		s.notifyEmailFailure(requesterID, *user, "não foi possível gerar o convite")
		return err
	}
	return nil
}

// UpdateUser atualiza um usuário existente
func (s *UserService) UpdateUser(id uint, req domain.UpdateUserRequest, requesterRole string) (*domain.ApiUser, error) {
	// Validar dados
	req.Normalize()
	if err := s.validator.ValidateForUpdate(id, req); err != nil {
		return nil, err
	}

	if req.RoleID != 0 {
		if err := s.guardDeveloperRoleAssignment(req.RoleID, requesterRole); err != nil {
			return nil, err
		}
	}
	hiddenRole, err := s.hiddenRoleID(requesterRole)
	if err != nil {
		return nil, err
	}

	// Com a linha travada: "nunca entrou" vale no momento da gravação, e um usuário excluído nesse meio tempo não
	// é regravado.
	var user *domain.User
	roleChanged := false
	err = s.userRepo.Transaction(func(tx repository.UserRepository) error {
		if err := tx.LockIdentities(); err != nil {
			return err
		}
		var err error
		if user, err = lockVisibleUser(tx, id, hiddenRole); err != nil {
			return err
		}
		var errs validator.ValidationErrors
		if err := validator.CheckIdentityChange(tx, user, req, &errs); err != nil {
			return err
		}
		if errs.HasErrors() {
			return errs
		}

		// Atualizar campos
		if req.Username != "" {
			user.Username = req.Username
		}
		if req.Name != "" {
			user.Name = req.Name
		}
		if req.Email != "" {
			user.Email = req.Email
		}
		if req.Phone != "" {
			user.Phone = req.Phone
		}

		if req.RoleID != 0 && req.RoleID != user.RoleID {
			user.RoleID = req.RoleID
			roleChanged = true
		}

		if req.IsActive != nil {
			user.IsActive = *req.IsActive
		}

		// Sempre atribui (não "if != nil, então mexe") — CompanyID é *uint
		// porque o valor de negócio nulo é "usuário master, sem empresa
		// vinculada", não "campo não enviado". O formulário do frontend sempre
		// manda o estado atual do Select, incluindo null explícito quando o
		// usuário limpa pra virar master — se essa atribuição fosse condicional
		// a `!= nil`, nunca daria pra desvincular a empresa de um usuário depois
		// de vinculada (achado testando: usuário limpava o Select, salvava, e a
		// empresa continuava lá).
		user.CompanyID = req.CompanyID

		return tx.Update(user)
	})
	if err != nil {
		return nil, err
	}

	// Se o perfil mudou, resetar as permissões copiando as do novo perfil (template)
	if roleChanged {
		role, err := s.roleRepo.FindByIDWithPermissions(req.RoleID)
		if err == nil && role != nil && len(role.Permissions) > 0 {
			var permIDs []uint
			for _, perm := range role.Permissions {
				permIDs = append(permIDs, perm.ID)
			}
			_ = s.userRepo.UpdatePermissions(user, permIDs)
		}
	}

	// Buscar usuário completo com relacionamentos
	completeUser, err := s.userRepo.FindByIDWithRole(user.ID)
	if err != nil {
		return nil, err
	}

	// Converter para DTO
	userDTO := domain.ApiUserFromModel(*completeUser)
	return &userDTO, nil
}

// ChangePassword altera a senha de um usuário
func (s *UserService) ChangePassword(id uint, currentPassword, newPassword string, isAdmin bool) error {
	// Validar dados
	req := domain.ChangePasswordRequest{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	}
	if err := s.validator.ValidatePasswordChange(id, req, isAdmin); err != nil {
		return err
	}

	// Buscar usuário
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return utils.ErrNotFound
	}

	// Se não for admin, verificar a senha atual
	if !isAdmin && !utils.CheckPasswordHash(currentPassword, user.PasswordHash) {
		return utils.ErrInvalidCredentials
	}

	// Hash da nova senha
	passwordHash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Atualizar senha. Quando o próprio usuário troca a senha, a troca obrigatória (se havia) está cumprida.
	return s.userRepo.UpdatePassword(user.ID, passwordHash, !isAdmin)
}

// DeleteUser exclui (soft delete) um usuário que nunca entrou no sistema e invalida os links abertos dele.
func (s *UserService) DeleteUser(id uint, requesterRole string) error {
	hiddenRole, err := s.hiddenRoleID(requesterRole)
	if err != nil {
		return err
	}
	return s.userRepo.Transaction(func(tx repository.UserRepository) error {
		user, err := lockVisibleUser(tx, id, hiddenRole)
		if err != nil {
			return err
		}
		if user.LastLogin != nil {
			return ErrUserHasLoggedIn
		}
		if err := tx.Delete(id); err != nil {
			return err
		}
		return tx.CloseOpenTokens(id)
	})
}

// UpdateUserPermissions atualiza as permissões diretas de um usuário
func (s *UserService) UpdateUserPermissions(id uint, permissionIDs []uint, requesterRole string) (*domain.ApiUserDetail, error) {
	// Validar a operação
	if err := s.validator.ValidatePermissionUpdate(id, permissionIDs); err != nil {
		return nil, err
	}

	// Buscar usuário
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, utils.ErrNotFound
	}
	if hidden, err := s.isHiddenFromRequester(user, requesterRole); err != nil {
		return nil, err
	} else if hidden {
		return nil, utils.ErrNotFound
	}

	// Atualizar permissões
	if err := s.userRepo.UpdatePermissions(user, permissionIDs); err != nil {
		return nil, err
	}

	// Buscar usuário completo com as permissões atualizadas
	completeUser, err := s.userRepo.FindByIDWithPermissions(id)
	if err != nil {
		return nil, err
	}

	userDetailDTO := domain.ApiUserDetailFromModel(*completeUser)
	return &userDetailDTO, nil
}

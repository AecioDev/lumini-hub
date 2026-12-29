package domain

import (
	"time"

	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// User representa um usuário do sistema
type User struct {
	gorm.Model

	Username     string       `gorm:"size:50;not null;uniqueIndex:idx_users_username,where:deleted_at IS NULL" json:"username"`
	PasswordHash string       `gorm:"size:255;not null;column:password_hash" json:"-"`
	Name         string       `gorm:"size:100;not null" json:"name"`
	Email        string       `gorm:"size:100;uniqueIndex:idx_users_email,where:deleted_at IS NULL" json:"email"`
	Phone        string       `gorm:"size:20" json:"phone"`
	IsActive     bool         `gorm:"default:true" json:"is_active"`
	LastLogin    *time.Time   `json:"last_login"`
	RoleID       uint         `json:"role_id"`
	Role         *Role        `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Permissions  []Permission `gorm:"many2many:user_permissions;" json:"permissions,omitempty"`

	// CompanyID referencia Company (api.core) por ID puro, sem GORM relation
	// cross-service (mesmo padrão de Customer/User descrito no CLAUDE.md).
	// Nulo = usuário "master": vê todas as Empresas a partir de qualquer
	// Matriz (ver regra de visibilidade em plano_empresa.md). Não nulo =
	// usuário só vê a própria Empresa, exceto com companies.hierarchy.view.
	CompanyID *uint `json:"company_id"`

	// MustChangePassword obriga a troca da senha no primeiro acesso: depois do login o frontend leva o
	// usuário à tela de troca, e o próprio usuário trocando a senha (ChangePassword ou o link do e-mail)
	// desliga a marca. Vale para o cadastro sem convite, em que quem cadastra conhece a senha inicial.
	MustChangePassword bool `gorm:"not null;default:false" json:"must_change_password"`

	// ActiveCompanyID é a Company que o usuário está "operando como" no
	// momento — só é uma escolha real pra quem enxerga mais de uma Company
	// (master, ou tem companies.hierarchy.view); pra todo mundo mais é
	// sempre igual a CompanyID. Revalidado a cada leitura via
	// utils.ResolveActiveCompany — nunca confiar cegamente neste valor.
	ActiveCompanyID *uint `json:"active_company_id"`
}

// TableName especifica o nome da tabela
func (User) TableName() string {
	return "users"
}

// CreateUserRequest representa os dados para criar um novo usuário
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	// Password é obrigatório sem convite (o validator confere); com SendInvite o usuário define a própria
	// senha pelo link e o campo é ignorado.
	Password  string `json:"password" binding:"omitempty,min=6,max=72"`
	Name      string `json:"name" binding:"required,max=100"`
	Email     string `json:"email" binding:"required,email,max=100"`
	Phone     string `json:"phone" binding:"omitempty,max=20"`
	RoleID    uint   `json:"role_id" binding:"required"`
	CompanyID *uint  `json:"company_id"`

	// SendInvite cria o usuário sem senha utilizável e envia um e-mail de convite com o link para ele
	// definir a senha.
	SendInvite bool `json:"send_invite"`
	// MustChangePassword (só sem convite): exige a troca da senha no primeiro acesso.
	MustChangePassword bool `json:"must_change_password"`
}

// UserFilterRequest define os parâmetros da busca filtrada e paginada de usuários (POST /users/filter).
// Search procura no nome, no usuário (login) e no e-mail.
type UserFilterRequest struct {
	Search   string `json:"search" binding:"omitempty,max=100"`
	RoleID   *uint  `json:"role_id"`
	IsActive *bool  `json:"is_active"`

	PageNo        *int   `json:"page_no"`
	PageSize      *int   `json:"page_size"`
	OrderByColumn string `json:"order_by_column" binding:"omitempty,max=50"`
	IsAsc         *bool  `json:"is_asc"`
}

// UpdateUserRequest representa os dados para atualizar um usuário
type UpdateUserRequest struct {
	// Username só muda enquanto o usuário não fez o primeiro login; ausente ou igual ao atual, nada muda. O mínimo
	// de 3 caracteres é conferido no validator, só quando o nome muda.
	Username  string `json:"username" binding:"omitempty,max=50"`
	Name      string `json:"name" binding:"omitempty,max=100"`
	Email     string `json:"email" binding:"omitempty,email,max=100"`
	Phone     string `json:"phone" binding:"omitempty,max=20"`
	RoleID    uint   `json:"role_id"`
	IsActive  *bool  `json:"is_active"`
	CompanyID *uint  `json:"company_id"`
}

// Normalize ajusta o nome da pessoa ao formato em que é gravado. Chame antes de validar.
func (r *CreateUserRequest) Normalize() { r.Name = utils.FormatName(r.Name) }

// Normalize é o do cadastro; nome ausente continua significando "não mudar".
func (r *UpdateUserRequest) Normalize() { r.Name = utils.FormatName(r.Name) }

// ChangePasswordRequest representa os dados para alterar a senha
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6,max=72"`
}

// ApiUser representa os dados de um usuário que são seguros para enviar ao frontend
type ApiUser struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	Email     string `json:"email,omitempty"`
	RoleID    uint   `json:"role_id"`
	Role      string `json:"role,omitempty"`
	IsActive  bool   `json:"is_active"`
	CompanyID *uint  `json:"company_id"`
	// PendingInvite: o usuário nunca entrou no sistema (a lista oferece "Reenviar convite" para ele).
	PendingInvite bool `json:"pending_invite"`
}

// ApiUserRole representa os dados básicos do papel do usuário, sem incluir as permissões aninhadas
type ApiUserRole struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ApiUserDetail representa os dados detalhados de um usuário
type ApiUserDetail struct {
	ID        uint        `json:"id"`
	Username  string      `json:"username"`
	Name      string      `json:"name"`
	Email     string      `json:"email,omitempty"`
	Phone     string      `json:"phone"`
	RoleID    uint        `json:"role_id"`
	Role      ApiUserRole `json:"role"`
	IsActive  bool        `json:"is_active"`
	LastLogin string      `json:"last_login,omitempty"`
	CompanyID *uint       `json:"company_id"`
	// PendingInvite: o usuário nunca entrou no sistema (pode ter o nome de usuário corrigido e ser excluído).
	PendingInvite bool `json:"pending_invite"`
	// MustChangePassword: o frontend leva o usuário à tela de troca de senha antes de qualquer outra.
	MustChangePassword bool `json:"must_change_password"`
	// ActiveCompanyID/ActiveCompanyName/RequiresCompanySelection/
	// VisibleCompanies só vêm com valor "de verdade" (revalidado) na
	// resposta de login/refresh/me — ver AuthService. Em outras respostas de
	// ApiUserDetail (ex.: admin olhando outro usuário) ActiveCompanyID é só
	// o valor bruto salvo, sem repetir a validação, e os outros três ficam
	// vazios. VisibleCompanies é proposital e propositalmente "sem
	// permission" (utils.ResolveCompanyOptions) — mostrar em qual empresa o
	// próprio usuário está e trocar entre as que ele já enxerga é identidade
	// de sessão, não administração do cadastro (isso continua exigindo
	// companies.view, em GET /companies).
	ActiveCompanyID          *uint                 `json:"active_company_id"`
	ActiveCompanyName        string                `json:"active_company_name,omitempty"`
	RequiresCompanySelection bool                  `json:"requires_company_selection,omitempty"`
	VisibleCompanies         []utils.CompanyOption `json:"visible_companies,omitempty"`
	Permissions              []ApiPermission       `json:"permissions,omitempty"`
	MenuItems                []ApiUserMenuItem     `json:"menu_items,omitempty"`
	// FavoriteMenuItemIDs: itens do menu que o usuário marcou como favoritos, na ordem do cabeçalho
	// (só preenchido no login/refresh/me). Sem omitempty: a lista vazia chega como [].
	FavoriteMenuItemIDs []uint `json:"favorite_menu_item_ids"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

// ApiUserListPaginated representa uma lista paginada de usuários
type ApiUserListPaginated struct {
	Users      []ApiUser            `json:"users"`
	Pagination *utils.ApiPagination `json:"pagination,omitempty"`
}

// LoginSuccessResponse representa a resposta para um login de sucesso
type LoginSuccessResponse struct {
	User ApiUserDetail `json:"user"`
}

// RefreshTokenSuccessResponse representa a resposta para um refresh de token com sucesso
type RefreshTokenSuccessResponse struct {
	User ApiUserDetail `json:"user"`
}

// ApiUserFromModel converte um modelo User para ApiUser
func ApiUserFromModel(u User) ApiUser {
	dto := ApiUser{
		ID:        u.ID,
		Username:  u.Username,
		Name:      u.Name,
		Email:     u.Email,
		RoleID:    u.RoleID,
		IsActive:  u.IsActive,
		CompanyID: u.CompanyID,

		PendingInvite: u.LastLogin == nil,
	}

	// Adicionar o nome do perfil se estiver carregado
	if u.Role != nil && u.Role.ID != 0 {
		dto.Role = u.Role.Name
	}

	return dto
}

// ApiUserDetailFromModel converte um modelo User para ApiUserDetail
func ApiUserDetailFromModel(u User) ApiUserDetail {
	dto := ApiUserDetail{
		ID:              u.ID,
		Username:        u.Username,
		Name:            u.Name,
		Email:           u.Email,
		Phone:           u.Phone,
		RoleID:          u.RoleID,
		IsActive:        u.IsActive,
		CompanyID:       u.CompanyID,
		ActiveCompanyID: u.ActiveCompanyID,

		PendingInvite:      u.LastLogin == nil,
		MustChangePassword: u.MustChangePassword,
		CreatedAt:          u.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:          u.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	// Adicionar o último login se existir
	if u.LastLogin != nil {
		dto.LastLogin = u.LastLogin.Format("2006-01-02 15:04:05")
	}

	// Adicionar o perfil se estiver carregado
	if u.Role != nil && u.Role.ID != 0 {
		dto.Role = ApiUserRole{
			ID:          u.Role.ID,
			Name:        u.Role.Name,
			Description: u.Role.Description,
			CreatedAt:   u.Role.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   u.Role.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	// Adicionar permissões do usuário (lidas da relação direta user_permissions)
	if len(u.Permissions) > 0 {
		permissionDTOs := make([]ApiPermission, 0, len(u.Permissions))
		for _, perm := range u.Permissions {
			permissionDTOs = append(permissionDTOs, ApiPermissionFromModel(perm))
		}
		dto.Permissions = permissionDTOs
	}

	return dto
}

// UpdateUserPermissionsRequest representa os dados para atualizar permissões de um usuário
type UpdateUserPermissionsRequest struct {
	PermissionIDs []uint `json:"permission_ids" binding:"required"`
}

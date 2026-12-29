package repository

import (
	"errors"
	"strings"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// identityLockKey é a chave do advisory lock que põe em fila as gravações de nome de usuário e e-mail.
const identityLockKey = 7424100088

// UserRepository define as operações de acesso a dados para usuários
type UserRepository interface {
	Repository
	FindAll(pagination *utils.Pagination, hideRoleName string) ([]domain.User, error)
	FindByFilter(filter domain.UserFilterRequest, pagination *utils.Pagination, hideRoleName string) ([]domain.User, error)
	FindByID(id uint) (*domain.User, error)
	FindByIDWithRole(id uint) (*domain.User, error)
	FindByUsername(username string) (*domain.User, error)
	FindByEmail(email string) (*domain.User, error)
	Create(user *domain.User) error
	Update(user *domain.User) error
	Delete(id uint) error
	ExistsByUsername(username string) (bool, error)
	ExistsByEmail(email string) (bool, error)
	ExistsByUsernameExcept(username string, id uint) (bool, error)
	ExistsByEmailExcept(email string, id uint) (bool, error)
	CountByRoleID(roleID uint) (int64, error)
	FindNamesByIDs(ids []uint, developerRoleName string) ([]domain.UserNameRecord, error)
	UpdatePermissions(user *domain.User, permissionIDs []uint) error
	FindByIDWithPermissions(id uint) (*domain.User, error)
	// Transaction roda fn com um repositório preso a uma transação: dentro dela use só o que ele receber.
	Transaction(fn func(tx UserRepository) error) error
	LockIdentities() error
	LockByID(id uint) (*domain.User, error)
	UpdatePassword(id uint, passwordHash string, clearMustChange bool) error
	CloseOpenTokens(userID uint) error
}

// Transaction roda fn numa transação.
func (r *GormUserRepository) Transaction(fn func(tx UserRepository) error) error {
	return r.GetDB().Transaction(func(tx *gorm.DB) error { return fn(NewUserRepository(tx)) })
}

// LockIdentities (só em transação) impede que dois cadastros simultâneos passem pela conferência de nome de usuário
// ou e-mail em uso: o índice único diferencia maiúsculas, a conferência não. Pegue antes do LockByID.
func (r *GormUserRepository) LockIdentities() error {
	return r.GetDB().Exec("SELECT pg_advisory_xact_lock(?)", identityLockKey).Error
}

// LockByID (só em transação) busca o usuário não excluído travando a linha até o fim da transação.
func (r *GormUserRepository) LockByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.GetDB().Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// UpdatePassword grava só a senha (e desliga a troca obrigatória, se pedido): regravar o usuário inteiro a partir de
// uma leitura antiga poderia apagar o último acesso ou desfazer uma exclusão.
func (r *GormUserRepository) UpdatePassword(id uint, passwordHash string, clearMustChange bool) error {
	values := map[string]any{"password_hash": passwordHash}
	if clearMustChange {
		values["must_change_password"] = false
	}
	result := r.GetDB().Model(&domain.User{}).Where("id = ?", id).Updates(values)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return utils.ErrNotFound
	}
	return nil
}

// CloseOpenTokens invalida os links de senha e de convite ainda abertos do usuário.
func (r *GormUserRepository) CloseOpenTokens(userID uint) error {
	return r.GetDB().Model(&domain.PasswordResetToken{}).
		Where("user_id = ? AND used_at IS NULL", userID).
		Update("used_at", time.Now()).Error
}

// GormUserRepository implementa UserRepository usando GORM
type GormUserRepository struct {
	*BaseRepository
}

// NewUserRepository cria um novo repository de usuários
func NewUserRepository(db *gorm.DB) UserRepository {
	return &GormUserRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// FindAll retorna todos os usuários com paginação. hideRoleName, quando não
// vazio, exclui da listagem qualquer usuário cujo Perfil tenha esse nome
// (usado para esconder usuários do perfil DEVELOP de quem não é DEVELOP) —
// filtrado via subquery, não em memória, pra não bagunçar o total da paginação.
func (r *GormUserRepository) FindAll(pagination *utils.Pagination, hideRoleName string) ([]domain.User, error) {
	return r.FindByFilter(domain.UserFilterRequest{}, pagination, hideRoleName)
}

// FindByFilter é o FindAll com os filtros de UserFilterRequest. Todo valor entra como parâmetro (?).
func (r *GormUserRepository) FindByFilter(filter domain.UserFilterRequest, pagination *utils.Pagination, hideRoleName string) ([]domain.User, error) {
	var users []domain.User

	query := r.GetDB().Model(&domain.User{}).Preload("Role")
	if hideRoleName != "" {
		query = query.Where("role_id NOT IN (SELECT id FROM roles WHERE name = ?)", hideRoleName)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("(name ILIKE ? OR username ILIKE ? OR email ILIKE ?)", like, like, like)
	}
	if filter.RoleID != nil && *filter.RoleID > 0 {
		query = query.Where("role_id = ?", *filter.RoleID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	paginatedQuery, err := utils.Paginate(&domain.User{}, pagination, query)
	if err != nil {
		return nil, err
	}

	if err := paginatedQuery.Find(&users).Error; err != nil {
		return nil, err
	}

	return users, nil
}

// FindByID busca um usuário pelo ID
func (r *GormUserRepository) FindByID(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.GetDB().First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByIDWithRole busca um usuário pelo ID e carrega o relacionamento com Role e Permissions
func (r *GormUserRepository) FindByIDWithRole(id uint) (*domain.User, error) {
	var user domain.User
	if err := r.GetDB().Preload("Role").Preload("Role.Permissions").Preload("Permissions").First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByIDWithPermissions busca um usuário pelo ID e carrega o relacionamento com Permissions e Role
func (r *GormUserRepository) FindByIDWithPermissions(id uint) (*domain.User, error) {
	return r.FindByIDWithRole(id)
}

// UpdatePermissions atualiza as permissões diretas de um usuário
func (r *GormUserRepository) UpdatePermissions(user *domain.User, permissionIDs []uint) error {
	var permissions []domain.Permission
	
	if len(permissionIDs) > 0 {
		if err := r.GetDB().Where("id IN ?", permissionIDs).Find(&permissions).Error; err != nil {
			return err
		}
		if len(permissions) != len(permissionIDs) {
			return errors.New("uma ou mais permissões não existem")
		}
	}

	// Atualizar permissões do usuário na tabela associativa user_permissions
	return r.GetDB().Model(user).Association("Permissions").Replace(&permissions)
}


// FindByUsername busca um usuário pelo nome de usuário
func (r *GormUserRepository) FindByUsername(username string) (*domain.User, error) {
	var user domain.User
	if err := r.GetDB().Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByEmail busca um usuário pelo email
func (r *GormUserRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	if err := r.GetDB().Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Create cria um novo usuário
func (r *GormUserRepository) Create(user *domain.User) error {
	return r.GetDB().Create(user).Error
}

// Update atualiza um usuário existente
func (r *GormUserRepository) Update(user *domain.User) error {
	return r.GetDB().Save(user).Error
}

// Delete exclui um usuário (soft delete)
func (r *GormUserRepository) Delete(id uint) error {
	return r.GetDB().Delete(&domain.User{}, id).Error
}

// ExistsByUsername verifica se existe um usuário com o nome de usuário especificado
func (r *GormUserRepository) ExistsByUsername(username string) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.User{}).Where("LOWER(username) = LOWER(?)", username).Count(&count).Error
	return count > 0, err
}

// ExistsByEmail verifica se existe um usuário com o email especificado
func (r *GormUserRepository) ExistsByEmail(email string) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.User{}).Where("LOWER(email) = LOWER(?)", email).Count(&count).Error
	return count > 0, err
}

// ExistsByUsernameExcept verifica se existe um usuário com o nome de usuário especificado, exceto o usuário com o ID especificado
func (r *GormUserRepository) ExistsByUsernameExcept(username string, id uint) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.User{}).Where("LOWER(username) = LOWER(?) AND id != ?", username, id).Count(&count).Error
	return count > 0, err
}

// ExistsByEmailExcept verifica se existe um usuário com o email especificado, exceto o usuário com o ID especificado
func (r *GormUserRepository) ExistsByEmailExcept(email string, id uint) (bool, error) {
	var count int64
	err := r.GetDB().Model(&domain.User{}).Where("LOWER(email) = LOWER(?) AND id != ?", email, id).Count(&count).Error
	return count > 0, err
}

// CountByRoleID conta quantos usuários estão usando um determinado perfil
func (r *GormUserRepository) CountByRoleID(roleID uint) (int64, error) {
	var count int64
	err := r.GetDB().Model(&domain.User{}).Where("role_id = ?", roleID).Count(&count).Error
	return count, err
}

// FindNamesByIDs devolve nome e situação dos usuários pedidos, inclusive os excluídos, marcando os do
// Perfil developerRoleName. IDs inexistentes ficam de fora.
func (r *GormUserRepository) FindNamesByIDs(ids []uint, developerRoleName string) ([]domain.UserNameRecord, error) {
	var records []domain.UserNameRecord
	err := r.GetDB().Unscoped().Model(&domain.User{}).
		Select("id, name, deleted_at IS NOT NULL AS deleted, COALESCE(role_id IN (SELECT id FROM roles WHERE name = ?), FALSE) AS is_developer", developerRoleName).
		Where("id IN ?", ids).Order("id").
		Scan(&records).Error
	return records, err
}

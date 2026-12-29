package validator

import (
	"unicode/utf8"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
)

type UserValidator struct {
	userRepo repository.UserRepository
	roleRepo repository.RoleRepository
	permRepo repository.PermissionRepository
}

// NewUserValidator cria um novo validador de usuários
func NewUserValidator(userRepo repository.UserRepository, roleRepo repository.RoleRepository, permRepo repository.PermissionRepository) *UserValidator {
	return &UserValidator{
		userRepo: userRepo,
		roleRepo: roleRepo,
		permRepo: permRepo,
	}
}

// ValidateForCreation valida os dados para criação de um usuário
func (v *UserValidator) ValidateForCreation(req domain.CreateUserRequest) error {
	var errors ValidationErrors

	// Só espaços passa pelo "required" e fica vazio depois de normalizado
	if req.Name == "" {
		errors.AddError("name", "nome é obrigatório")
	}

	// Verificar se o username e o email já existem
	if err := CheckNewIdentity(v.userRepo, req, &errors); err != nil {
		return err
	}

	// Verificar se o perfil existe
	role, err := v.roleRepo.FindByID(req.RoleID)
	if err != nil {
		return err
	}
	if role == nil {
		errors.AddError("role_id", "perfil não encontrado")
	}

	// Verificar senha: com convite o usuário define a própria pelo link; sem convite, quem cadastra informa uma
	if !req.SendInvite && len(req.Password) < 6 {
		errors.AddError("password", "senha deve ter pelo menos 6 caracteres")
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// CheckNewIdentity acrescenta a errs o nome de usuário e o e-mail que já estão em uso (sem diferenciar maiúsculas,
// só entre os não excluídos).
func CheckNewIdentity(repo repository.UserRepository, req domain.CreateUserRequest, errs *ValidationErrors) error {
	exists, err := repo.ExistsByUsername(req.Username)
	if err != nil {
		return err
	}
	if exists {
		errs.AddError("username", "nome de usuário já está em uso")
	}
	if req.Email == "" {
		return nil
	}
	exists, err = repo.ExistsByEmail(req.Email)
	if err != nil {
		return err
	}
	if exists {
		errs.AddError("email", "email já está em uso")
	}
	return nil
}

// CheckIdentityChange confere a troca de nome de usuário e de e-mail. Só o que muda é conferido, para quem já está em
// conflito continuar editando os outros campos. O nome de usuário só muda antes do primeiro acesso.
func CheckIdentityChange(repo repository.UserRepository, user *domain.User, req domain.UpdateUserRequest, errs *ValidationErrors) error {
	if req.Username != "" && req.Username != user.Username {
		switch {
		case user.LastLogin != nil:
			errs.AddError("username", "o nome de usuário não pode mudar depois do primeiro acesso")
		case utf8.RuneCountInString(req.Username) < 3:
			errs.AddError("username", "nome de usuário deve ter pelo menos 3 caracteres")
		default:
			exists, err := repo.ExistsByUsernameExcept(req.Username, user.ID)
			if err != nil {
				return err
			}
			if exists {
				errs.AddError("username", "nome de usuário já está em uso")
			}
		}
	}
	if req.Email != "" && req.Email != user.Email {
		exists, err := repo.ExistsByEmailExcept(req.Email, user.ID)
		if err != nil {
			return err
		}
		if exists {
			errs.AddError("email", "email já está em uso")
		}
	}
	return nil
}

// ValidateForUpdate valida os dados para atualização de um usuário
func (v *UserValidator) ValidateForUpdate(id uint, req domain.UpdateUserRequest) error {
	var errors ValidationErrors

	// Verificar se o usuário existe
	user, err := v.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		errors.AddError("id", "usuário não encontrado")
		return errors
	}

	// Nome de usuário e email (o service confere de novo dentro da transação)
	if err := CheckIdentityChange(v.userRepo, user, req, &errors); err != nil {
		return err
	}

	// Verificar se o perfil existe (se fornecido)
	if req.RoleID != 0 && req.RoleID != user.RoleID {
		role, err := v.roleRepo.FindByID(req.RoleID)
		if err != nil {
			return err
		}
		if role == nil {
			errors.AddError("role_id", "perfil não encontrado")
		}
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// ValidatePasswordChange valida os dados para alteração de senha
func (v *UserValidator) ValidatePasswordChange(id uint, req domain.ChangePasswordRequest, isAdmin bool) error {
	var errors ValidationErrors

	// Verificar se o usuário existe
	user, err := v.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		errors.AddError("id", "usuário não encontrado")
		return errors
	}

	// Verificar nova senha
	if len(req.NewPassword) < 6 {
		errors.AddError("new_password", "nova senha deve ter pelo menos 6 caracteres")
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// ValidatePermissionUpdate valida a atualização de permissões de um usuário
func (v *UserValidator) ValidatePermissionUpdate(id uint, permissionIDs []uint) error {
	var errors ValidationErrors

	// Verificar se o usuário existe
	user, err := v.userRepo.FindByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		errors.AddError("id", "usuário não encontrado")
		return errors
	}

	// Verificar se todas as permissões existem
	if len(permissionIDs) > 0 {
		permissions, err := v.permRepo.FindByIDs(permissionIDs)
		if err != nil {
			return err
		}
		if len(permissions) != len(permissionIDs) {
			errors.AddError("permission_ids", "uma ou mais permissões não existem")
		}
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}


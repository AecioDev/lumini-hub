package validator

import (
	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
)

// SupplierValidator valida regras de negócio relacionadas a fornecedores: as comuns de personRules. O
// celular pode repetir (um representante atende várias marcas). Os dados precisam chegar normalizados
// (ver NormalizePerson).
type SupplierValidator struct {
	rules personRules
}

// NewSupplierValidator cria um novo validador de fornecedores
func NewSupplierValidator(uow repository.UnitOfWork) *SupplierValidator {
	return &SupplierValidator{rules: personRules{
		uow:           uow,
		label:         "fornecedor",
		documentInUse: uow.Suppliers().ExistsByDocumentExcept,
		uniqueMobile:  false,
	}}
}

// ValidateForCreation valida os dados para criação de um fornecedor
func (v *SupplierValidator) ValidateForCreation(req domain.PersonData) error {
	return v.rules.validate(domain.PersonRecord{}, req)
}

// ValidateForUpdate valida os dados para atualização de um fornecedor. `current` é o fornecedor como está no
// banco, com contatos e endereços carregados.
func (v *SupplierValidator) ValidateForUpdate(current *domain.Supplier, req domain.PersonData) error {
	if current == nil {
		var errors ValidationErrors
		errors.AddError("id", "fornecedor não encontrado")
		return errors
	}
	return v.rules.validate(current.Record(), req)
}

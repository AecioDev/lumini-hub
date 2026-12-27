package validator

import (
	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
)

// CustomerValidator valida regras de negócio relacionadas a clientes: as comuns de personRules, mais o
// celular único entre clientes. Os dados precisam chegar normalizados (ver NormalizePerson).
type CustomerValidator struct {
	rules personRules
}

// NewCustomerValidator cria um novo validador de clientes
func NewCustomerValidator(uow repository.UnitOfWork) *CustomerValidator {
	return &CustomerValidator{rules: personRules{
		uow:           uow,
		label:         "cliente",
		documentInUse: uow.Customers().ExistsByDocumentExcept,
		uniqueMobile:  true,
	}}
}

// ValidateForCreation valida os dados para criação de um cliente
func (v *CustomerValidator) ValidateForCreation(req domain.PersonData) error {
	return v.rules.validate(domain.PersonRecord{}, req)
}

// ValidateForUpdate valida os dados para atualização de um cliente. `current` é o cliente como está no
// banco, com contatos e endereços carregados.
func (v *CustomerValidator) ValidateForUpdate(current *domain.Customer, req domain.PersonData) error {
	if current == nil {
		var errors ValidationErrors
		errors.AddError("id", "cliente não encontrado")
		return errors
	}
	return v.rules.validate(current.Record(), req)
}

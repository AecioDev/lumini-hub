package validator

import (
	"unicode/utf8"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/utils"
)

// CustomerValidator valida regras de negócio relacionadas a clientes. As requisições precisam chegar
// normalizadas (ver NormalizeCustomerRequest).
type CustomerValidator struct {
	uow repository.UnitOfWork
}

// NewCustomerValidator cria um novo validador de clientes
func NewCustomerValidator(uow repository.UnitOfWork) *CustomerValidator {
	return &CustomerValidator{uow: uow}
}

// ValidateForCreation valida os dados para criação de um cliente
func (v *CustomerValidator) ValidateForCreation(req domain.CreateCustomerRequest) error {
	// Criar e editar têm os mesmos campos e as mesmas regras; sem cliente atual, nenhum item das listas
	// pode trazer id.
	return v.validate(domain.Customer{}, domain.UpdateCustomerRequest(req))
}

// ValidateForUpdate valida os dados para atualização de um cliente. `current` é o cliente como está no
// banco, com contatos e endereços carregados.
func (v *CustomerValidator) ValidateForUpdate(current *domain.Customer, req domain.UpdateCustomerRequest) error {
	if current == nil {
		var errors ValidationErrors
		errors.AddError("id", "cliente não encontrado")
		return errors
	}
	return v.validate(*current, req)
}

func (v *CustomerValidator) validate(current domain.Customer, req domain.UpdateCustomerRequest) error {
	var errors ValidationErrors

	if err := v.validateDocument(&errors, current.ID, req); err != nil {
		return err
	}

	validateCustomerName(&errors, req)

	if err := v.validateContacts(&errors, current, req.Contacts); err != nil {
		return err
	}
	if err := v.validateAddresses(&errors, current, req.Addresses); err != nil {
		return err
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// validateCustomerName confere o tamanho mínimo do nome, em letras e não em bytes ("Jó" tem 2). Na pessoa
// física vale o nome completo, então "Bo Li" é aceito; na jurídica, o nome fantasia.
func validateCustomerName(errors *ValidationErrors, req domain.UpdateCustomerRequest) {
	const minLength = 3
	if req.FirstName == "" {
		errors.AddError("first_name", "informe o nome")
		return
	}
	if req.PersonType == "J" {
		if utf8.RuneCountInString(req.FirstName) < minLength {
			errors.AddError("first_name", "o nome fantasia deve ter pelo menos 3 letras")
		}
		return
	}
	if utf8.RuneCountInString(utils.CollapseSpaces(req.FirstName+" "+req.LastName)) < minLength {
		errors.AddError("first_name", "o nome completo deve ter pelo menos 3 letras")
	}
}

// validateDocument confere o CPF/CNPJ conforme o tipo de pessoa: CPF opcional na física e CNPJ
// obrigatório na jurídica. customerID é 0 na criação.
func (v *CustomerValidator) validateDocument(errors *ValidationErrors, customerID uint, req domain.UpdateCustomerRequest) error {
	const field = "document_number"
	document := req.DocumentNumber

	switch req.PersonType {
	case "F":
		if document == "" {
			return nil
		}
		if !utils.IsValidCPF(document) {
			if utils.IsValidCNPJ(document) {
				errors.AddError(field, "pessoa física usa CPF; para informar um CNPJ, escolha pessoa jurídica")
			} else {
				errors.AddError(field, "CPF inválido")
			}
			return nil
		}
	case "J":
		if document == "" {
			errors.AddError(field, "CNPJ é obrigatório para pessoa jurídica")
			return nil
		}
		if !utils.IsValidCNPJ(document) {
			if utils.IsValidCPF(document) {
				errors.AddError(field, "pessoa jurídica usa CNPJ; para informar um CPF, escolha pessoa física")
			} else {
				errors.AddError(field, "CNPJ inválido")
			}
			return nil
		}
	default:
		errors.AddError("person_type", "tipo de pessoa inválido: use F (física) ou J (jurídica)")
		return nil
	}

	exists, err := v.uow.Customers().ExistsByDocumentExcept(document, customerID)
	if err != nil {
		return err
	}
	if exists {
		errors.AddError(field, "documento já está em uso")
	}
	return nil
}

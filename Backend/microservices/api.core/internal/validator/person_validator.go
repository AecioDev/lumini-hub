package validator

import (
	"unicode/utf8"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/utils"
)

// personRules são as regras de cadastro comuns a clientes e fornecedores, com o que muda entre eles. Os
// dados precisam chegar normalizados (ver NormalizePerson).
type personRules struct {
	uow   repository.UnitOfWork
	label string // "cliente" ou "fornecedor", para as mensagens
	// documentInUse diz se outro registro do mesmo cadastro já usa o documento
	documentInUse func(document string, exceptID uint) (bool, error)
	// uniqueMobile: o celular não pode estar em outro cliente. O do fornecedor pode repetir.
	uniqueMobile bool
}

// validate confere os dados de criar ou editar. `current` é o registro como está no banco; na criação vem
// vazio, e então nenhum item das listas pode trazer id.
func (r personRules) validate(current domain.PersonRecord, req domain.PersonData) error {
	var errors ValidationErrors

	if err := r.validateDocument(&errors, current.ID, req); err != nil {
		return err
	}

	validatePersonName(&errors, req)

	if err := r.validateContacts(&errors, current, req.Contacts); err != nil {
		return err
	}
	if err := r.validateAddresses(&errors, current, req.Addresses); err != nil {
		return err
	}

	if errors.HasErrors() {
		return errors
	}
	return nil
}

// validatePersonName confere o tamanho mínimo do nome, em letras e não em bytes ("Jó" tem 2). Na pessoa
// física vale o nome completo, então "Bo Li" é aceito; na jurídica, o nome fantasia.
func validatePersonName(errors *ValidationErrors, req domain.PersonData) {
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
// obrigatório na jurídica. personID é 0 na criação.
func (r personRules) validateDocument(errors *ValidationErrors, personID uint, req domain.PersonData) error {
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

	exists, err := r.documentInUse(document, personID)
	if err != nil {
		return err
	}
	if exists {
		errors.AddError(field, "documento já está em uso")
	}
	return nil
}

package validator

import (
	"fmt"
	"net/mail"
	"strings"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/utils"
)

// NormalizePerson deixa os dados de um cliente ou fornecedor do jeito que são validados, comparados e
// gravados: nomes de pessoas formatados ("Maria da Silva"), documento sem pontuação e em maiúsculas,
// telefone e CEP só com dígitos, textos sem espaços nas pontas e um principal em cada lista. As listas
// recebidas não são alteradas.
func NormalizePerson(req domain.PersonData) domain.PersonData {
	if req.PersonType == "F" {
		req.FirstName = utils.FormatName(req.FirstName)
		req.LastName = utils.FormatSurname(req.LastName)
	} else {
		// Nome fantasia fica como digitado: tem siglas ("JBS").
		req.FirstName = utils.CollapseSpaces(req.FirstName)
		req.LastName = utils.CollapseSpaces(req.LastName)
	}
	req.CompanyName = utils.CollapseSpaces(req.CompanyName)
	req.DocumentNumber = utils.NormalizeDocument(req.DocumentNumber)

	if req.Contacts != nil {
		contacts := make([]domain.ContactRequest, len(req.Contacts))
		hasPrimary := false
		for i, c := range req.Contacts {
			c.Contact = strings.TrimSpace(c.Contact)
			if c.Type == domain.ContactTypePhone || c.Type == domain.ContactTypeMobile {
				c.Contact = utils.RemoveMask(c.Contact)
			}
			c.Name = utils.FormatName(c.Name)
			hasPrimary = hasPrimary || c.IsPrimary
			contacts[i] = c
		}
		if !hasPrimary && len(contacts) > 0 {
			contacts[0].IsPrimary = true
		}
		req.Contacts = contacts
	}

	if req.Addresses != nil {
		addresses := make([]domain.AddressRequest, len(req.Addresses))
		hasPrimary := false
		for i, a := range req.Addresses {
			a.Street = strings.TrimSpace(a.Street)
			a.Number = strings.TrimSpace(a.Number)
			a.Neighborhood = strings.TrimSpace(a.Neighborhood)
			a.Complement = strings.TrimSpace(a.Complement)
			a.ZipCode = utils.RemoveMask(a.ZipCode)
			hasPrimary = hasPrimary || a.IsPrimary
			addresses[i] = a
		}
		if !hasPrimary && len(addresses) > 0 {
			addresses[0].IsPrimary = true
		}
		req.Addresses = addresses
	}

	return req
}

// listItem é o que as regras comuns às duas listas precisam saber de cada item
type listItem struct {
	id        uint
	isPrimary bool
}

// validateListItems confere o que vale para contatos e endereços: o id precisa ser de um item deste
// cadastro e aparecer uma vez só, e no máximo um item é o principal.
func validateListItems(errors *ValidationErrors, list, notOwned string, items []listItem, owned map[uint]bool) {
	seen := map[uint]bool{}
	primaries := 0
	for i, item := range items {
		if item.id != 0 {
			field := fmt.Sprintf("%s.%d.id", list, i)
			if !owned[item.id] {
				errors.AddError(field, notOwned)
			} else if seen[item.id] {
				errors.AddError(field, "item repetido na lista")
			}
			seen[item.id] = true
		}
		if item.isPrimary {
			primaries++
		}
	}
	if primaries > 1 {
		errors.AddError(list, "marque apenas um como principal")
	}
}

func (r personRules) validateContacts(errors *ValidationErrors, current domain.PersonRecord, contacts []domain.ContactRequest) error {
	if len(contacts) == 0 {
		errors.AddError("contacts", "informe pelo menos um contato")
		return nil
	}

	owned := map[uint]bool{}
	for _, c := range current.Contacts {
		owned[c.ID] = true
	}
	items := make([]listItem, len(contacts))
	for i, c := range contacts {
		items[i] = listItem{id: c.ID, isPrimary: c.IsPrimary}
	}
	validateListItems(errors, "contacts", "este contato não pertence a este "+r.label, items, owned)

	mobiles := []string{}
	mobileField := map[string]string{} // celular -> campo do item
	emails := map[string]bool{}        // em minúsculas, só para comparar: o e-mail é gravado como digitado
	for i, c := range contacts {
		field := fmt.Sprintf("contacts.%d.contact", i)
		switch c.Type {
		case domain.ContactTypePhone:
			if len(c.Contact) != 10 || !utils.IsDigits(c.Contact) {
				errors.AddError(field, "telefone fixo inválido: informe o DDD e os 8 números")
			}
		case domain.ContactTypeMobile:
			if len(c.Contact) != 11 || !utils.IsDigits(c.Contact) {
				errors.AddError(field, "celular inválido: informe o DDD e os 9 números")
				continue
			}
			if _, repeated := mobileField[c.Contact]; repeated {
				errors.AddError(field, "este celular está repetido na lista de contatos")
				continue
			}
			mobileField[c.Contact] = field
			mobiles = append(mobiles, c.Contact)
		case domain.ContactTypeEmail:
			if !isValidEmail(c.Contact) {
				errors.AddError(field, "e-mail inválido")
				continue
			}
			email := strings.ToLower(c.Contact)
			if emails[email] {
				errors.AddError(field, "este e-mail está repetido na lista de contatos")
			}
			emails[email] = true
		default:
			errors.AddError(fmt.Sprintf("contacts.%d.type", i), "tipo de contato inválido: use PHONE, MOBILE ou EMAIL")
		}
	}

	if !r.uniqueMobile {
		return nil
	}
	owners, err := r.uow.Contacts().FindMobileOwners(mobiles, current.ID)
	if err != nil {
		return err
	}
	for _, owner := range owners {
		name := strings.TrimSpace(owner.FirstName + " " + owner.LastName)
		errors.AddError(mobileField[owner.Contact], fmt.Sprintf("este celular já está no cadastro de %s (ID %d)", name, owner.CustomerID))
	}
	return nil
}

func (r personRules) validateAddresses(errors *ValidationErrors, current domain.PersonRecord, addresses []domain.AddressRequest) error {
	owned := map[uint]bool{}
	for _, a := range current.Addresses {
		owned[a.ID] = true
	}
	items := make([]listItem, len(addresses))
	cityIDs := []uint{}
	for i, a := range addresses {
		items[i] = listItem{id: a.ID, isPrimary: a.IsPrimary}
		if a.CityID != 0 {
			cityIDs = append(cityIDs, a.CityID)
		}
	}
	validateListItems(errors, "addresses", "este endereço não pertence a este "+r.label, items, owned)

	cities, err := r.uow.Geography().FindExistingCityIDs(cityIDs)
	if err != nil {
		return err
	}
	for i, a := range addresses {
		field := func(name string) string { return fmt.Sprintf("addresses.%d.%s", i, name) }
		if len(a.ZipCode) != 8 || !utils.IsDigits(a.ZipCode) {
			errors.AddError(field("zip_code"), "CEP inválido: informe os 8 números")
		}
		if a.Street == "" {
			errors.AddError(field("street"), "informe o logradouro")
		}
		if a.Neighborhood == "" {
			errors.AddError(field("neighborhood"), "informe o bairro")
		}
		if a.CityID == 0 {
			errors.AddError(field("city_id"), "informe a cidade")
		} else if !cities[a.CityID] {
			errors.AddError(field("city_id"), "cidade não encontrada")
		}
	}
	return nil
}

// isValidEmail aceita só o endereço puro (sem "Nome <...>"), com um domínio completo
func isValidEmail(value string) bool {
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return false
	}
	domainPart := value[strings.LastIndex(value, "@")+1:]
	return strings.Contains(domainPart, ".")
}

package service

import (
	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
)

// syncContacts deixa os contatos do cliente ou fornecedor iguais à lista enviada, já validada.
// `owner.Contacts` são os atuais. A ordem importa por causa do celular único do cliente: primeiro as exclusões, depois as alterações e
// por último as inclusões.
func syncContacts(uow repository.UnitOfWork, owner domain.PersonRecord, items []domain.ContactRequest) error {
	wanted := map[uint]domain.ContactRequest{}
	for _, item := range items {
		if item.ID != 0 {
			wanted[item.ID] = item
		}
	}

	var kept []domain.Contact
	var changedMobiles []uint
	for _, contact := range owner.Contacts {
		item, keep := wanted[contact.ID]
		if !keep {
			if err := uow.Contacts().Delete(contact.ID); err != nil {
				return err
			}
			continue
		}
		if contact.Type == domain.ContactTypeMobile && contact.Contact != item.Contact {
			changedMobiles = append(changedMobiles, contact.ID)
		}
		kept = append(kept, contact)
	}

	// Celulares que vão mudar soltam o número antes, senão trocar os números de dois contatos colidiria.
	if err := uow.Contacts().ReleaseMobiles(changedMobiles); err != nil {
		return err
	}
	for _, contact := range kept {
		applyContact(&contact, wanted[contact.ID])
		if err := uow.Contacts().Update(&contact); err != nil {
			return err
		}
	}

	for _, item := range items {
		if item.ID != 0 {
			continue
		}
		contact := domain.Contact{CustomerID: owner.CustomerID, SupplierID: owner.SupplierID}
		applyContact(&contact, item)
		if err := uow.Contacts().Create(&contact); err != nil {
			return err
		}
	}
	return nil
}

func applyContact(contact *domain.Contact, item domain.ContactRequest) {
	contact.Type = item.Type
	contact.Contact = item.Contact
	contact.Name = item.Name
	contact.IsPrimary = item.IsPrimary
}

// syncAddresses deixa os endereços do cliente ou fornecedor iguais à lista enviada, já validada.
// `owner.Addresses` são os atuais.
func syncAddresses(uow repository.UnitOfWork, owner domain.PersonRecord, items []domain.AddressRequest) error {
	wanted := map[uint]domain.AddressRequest{}
	for _, item := range items {
		if item.ID != 0 {
			wanted[item.ID] = item
		}
	}

	for _, address := range owner.Addresses {
		item, keep := wanted[address.ID]
		if !keep {
			if err := uow.Addresses().Delete(address.ID); err != nil {
				return err
			}
			continue
		}
		applyAddress(&address, item)
		if err := uow.Addresses().Update(&address); err != nil {
			return err
		}
	}

	for _, item := range items {
		if item.ID != 0 {
			continue
		}
		address := domain.Address{CustomerID: owner.CustomerID, SupplierID: owner.SupplierID}
		applyAddress(&address, item)
		if err := uow.Addresses().Create(&address); err != nil {
			return err
		}
	}
	return nil
}

func applyAddress(address *domain.Address, item domain.AddressRequest) {
	address.Street = item.Street
	address.Number = item.Number
	address.Neighborhood = item.Neighborhood
	address.Complement = item.Complement
	address.ZipCode = item.ZipCode
	address.CityID = item.CityID
	address.IsPrimary = item.IsPrimary
}

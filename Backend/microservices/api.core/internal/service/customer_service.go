package service

import (
	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/api.core/internal/validator"
	"lumini-hub/common/utils"
)

// CustomerService gerencia operações de negócios relacionadas a clientes
type CustomerService struct {
	uow repository.UnitOfWork
}

// NewCustomerService cria um novo serviço de clientes recebendo o Unit of Work
func NewCustomerService(uow repository.UnitOfWork) *CustomerService {
	return &CustomerService{uow: uow}
}

// GetCustomers retorna uma lista paginada de clientes (legada via GET)
func (s *CustomerService) GetCustomers(pagination *utils.Pagination) (*domain.ApiCustomerListPaginated, error) {
	// Utiliza o FindByFilter genérico sem filtros para obter todos paginados
	customers, err := s.uow.Customers().FindByFilter(domain.CustomerFilterRequest{}, pagination)
	if err != nil {
		return nil, err
	}

	customerDTOs := make([]domain.ApiCustomer, 0, len(customers))
	for _, customer := range customers {
		customerDTOs = append(customerDTOs, domain.ApiCustomerFromModel(customer))
	}

	return &domain.ApiCustomerListPaginated{
		Customer:   customerDTOs,
		Pagination: *utils.ApiPaginationFromModel(pagination),
	}, nil
}

// GetCustomersByFilter retorna clientes com filtros avançados e paginação (PostFilter)
func (s *CustomerService) GetCustomersByFilter(filter domain.CustomerFilterRequest) (*domain.ApiCustomerListPaginated, error) {
	// Normalizar dados de paginação do filtro
	pageNo := 1
	if filter.PageNo != nil && *filter.PageNo > 0 {
		pageNo = *filter.PageNo
	}
	pageSize := 10
	if filter.PageSize != nil && *filter.PageSize > 0 {
		pageSize = *filter.PageSize
	}

	orderBy := "id desc"
	if filter.OrderByColumn != "" {
		orderBy = filter.OrderByColumn
		isAsc := true
		if filter.IsAsc != nil {
			isAsc = *filter.IsAsc
		}
		if !isAsc {
			orderBy += " desc"
		} else {
			orderBy += " asc"
		}
	}

	pagination := utils.Pagination{
		Page:  pageNo,
		Limit: pageSize,
		Sort:  orderBy,
	}

	customers, err := s.uow.Customers().FindByFilter(filter, &pagination)
	if err != nil {
		return nil, err
	}

	customerDTOs := make([]domain.ApiCustomer, 0, len(customers))
	for _, customer := range customers {
		customerDTOs = append(customerDTOs, domain.ApiCustomerFromModel(customer))
	}

	return &domain.ApiCustomerListPaginated{
		Customer:   customerDTOs,
		Pagination: *utils.ApiPaginationFromModel(&pagination),
	}, nil
}

// GetCustomerByID busca um cliente pelo ID
func (s *CustomerService) GetCustomerByID(id uint) (*domain.ApiCustomerDetail, error) {
	customer, err := s.uow.Customers().FindByID(id)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, utils.ErrNotFound
	}

	customerDetailDTO := domain.ApiCustomerDetailFromModel(*customer)
	return &customerDetailDTO, nil
}

// CreateCustomer cria um novo cliente com os seus contatos e endereços, tudo na mesma transação. Devolve
// o mesmo DTO da consulta por ID, que é o que a auditoria compara.
func (s *CustomerService) CreateCustomer(req domain.CreateCustomerRequest, userID uint) (*domain.ApiCustomerDetail, error) {
	req = domain.CreateCustomerRequest(validator.NormalizeCustomerRequest(domain.UpdateCustomerRequest(req)))

	var saved *domain.Customer
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := validator.NewCustomerValidator(uow).ValidateForCreation(req); err != nil {
			return err
		}

		customer := domain.Customer{
			FirstName:      req.FirstName,
			LastName:       req.LastName,
			PersonType:     req.PersonType,
			DocumentNumber: req.DocumentNumber,
			CompanyName:    req.CompanyName,
			Notes:          req.Notes,
			CreatedByID:    &userID,
			IsActive:       true,
		}
		if err := uow.Customers().Create(&customer); err != nil {
			return err
		}
		if err := syncContacts(uow, customer, req.Contacts); err != nil {
			return err
		}
		if err := syncAddresses(uow, customer, req.Addresses); err != nil {
			return err
		}

		var err error
		saved, err = findCustomerOrNotFound(uow, customer.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	customerDTO := domain.ApiCustomerDetailFromModel(*saved)
	return &customerDTO, nil
}

// UpdateCustomer atualiza um cliente e substitui as suas listas de contatos e endereços, tudo na mesma
// transação. Sem `addresses` na requisição (nil), os endereços ficam como estão.
func (s *CustomerService) UpdateCustomer(id uint, req domain.UpdateCustomerRequest) (*domain.ApiCustomerDetail, error) {
	req = validator.NormalizeCustomerRequest(req)

	var saved *domain.Customer
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := uow.Customers().LockByID(id); err != nil {
			return err
		}
		customer, err := uow.Customers().FindByID(id)
		if err != nil {
			return err
		}
		if err := validator.NewCustomerValidator(uow).ValidateForUpdate(customer, req); err != nil {
			return err
		}

		customer.FirstName = req.FirstName
		customer.LastName = req.LastName
		customer.PersonType = req.PersonType
		customer.DocumentNumber = req.DocumentNumber
		customer.CompanyName = req.CompanyName
		customer.IsActive = req.IsActive
		customer.Notes = req.Notes
		if err := uow.Customers().Update(customer); err != nil {
			return err
		}
		if err := syncContacts(uow, *customer, req.Contacts); err != nil {
			return err
		}
		if req.Addresses != nil {
			if err := syncAddresses(uow, *customer, req.Addresses); err != nil {
				return err
			}
		}

		saved, err = findCustomerOrNotFound(uow, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	customerDTO := domain.ApiCustomerDetailFromModel(*saved)
	return &customerDTO, nil
}

// findCustomerOrNotFound busca o cliente com contatos, endereços e cidades; inexistente é ErrNotFound
func findCustomerOrNotFound(uow repository.UnitOfWork, id uint) (*domain.Customer, error) {
	customer, err := uow.Customers().FindByID(id)
	if err != nil {
		return nil, err
	}
	if customer == nil {
		return nil, utils.ErrNotFound
	}
	return customer, nil
}

// syncContacts deixa os contatos do cliente iguais à lista enviada, já validada. `customer.Contacts` são
// os atuais. A ordem importa por causa do celular único: primeiro as exclusões, depois as alterações e
// por último as inclusões.
func syncContacts(uow repository.UnitOfWork, customer domain.Customer, items []domain.ContactRequest) error {
	wanted := map[uint]domain.ContactRequest{}
	for _, item := range items {
		if item.ID != 0 {
			wanted[item.ID] = item
		}
	}

	var kept []domain.Contact
	var changedMobiles []uint
	for _, contact := range customer.Contacts {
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
		contact := domain.Contact{CustomerID: &customer.ID}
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

// syncAddresses deixa os endereços do cliente iguais à lista enviada, já validada. `customer.Addresses`
// são os atuais.
func syncAddresses(uow repository.UnitOfWork, customer domain.Customer, items []domain.AddressRequest) error {
	wanted := map[uint]domain.AddressRequest{}
	for _, item := range items {
		if item.ID != 0 {
			wanted[item.ID] = item
		}
	}

	for _, address := range customer.Addresses {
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
		address := domain.Address{CustomerID: &customer.ID}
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

// DeleteCustomer exclui (soft delete) um cliente com os seus contatos e endereços, na mesma transação: o
// celular dele volta a ficar livre para outro cadastro.
func (s *CustomerService) DeleteCustomer(id uint) error {
	return s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := uow.Customers().LockByID(id); err != nil {
			return err
		}
		if _, err := findCustomerOrNotFound(uow, id); err != nil {
			return err
		}
		if err := uow.Contacts().DeleteByCustomerID(id); err != nil {
			return err
		}
		if err := uow.Addresses().DeleteByCustomerID(id); err != nil {
			return err
		}
		return uow.Customers().Delete(id)
	})
}

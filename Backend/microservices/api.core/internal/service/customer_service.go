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
	data := validator.NormalizePerson(domain.PersonData(req))

	var saved *domain.Customer
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := validator.NewCustomerValidator(uow).ValidateForCreation(data); err != nil {
			return err
		}

		customer := domain.Customer{
			FirstName:      data.FirstName,
			LastName:       data.LastName,
			PersonType:     data.PersonType,
			DocumentNumber: data.DocumentNumber,
			CompanyName:    data.CompanyName,
			Notes:          data.Notes,
			CreatedByID:    &userID,
			IsActive:       true,
		}
		if err := uow.Customers().Create(&customer); err != nil {
			return err
		}
		if err := syncContacts(uow, customer.Record(), data.Contacts); err != nil {
			return err
		}
		if err := syncAddresses(uow, customer.Record(), data.Addresses); err != nil {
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
func (s *CustomerService) UpdateCustomer(id uint, req domain.UpdateCustomerRequest, userID uint) (*domain.ApiCustomerDetail, error) {
	data := validator.NormalizePerson(domain.PersonData(req))

	var saved *domain.Customer
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := uow.Customers().LockByID(id); err != nil {
			return err
		}
		customer, err := uow.Customers().FindByID(id)
		if err != nil {
			return err
		}
		if err := validator.NewCustomerValidator(uow).ValidateForUpdate(customer, data); err != nil {
			return err
		}

		customer.FirstName = data.FirstName
		customer.LastName = data.LastName
		customer.PersonType = data.PersonType
		customer.DocumentNumber = data.DocumentNumber
		customer.CompanyName = data.CompanyName
		customer.IsActive = data.IsActive
		customer.Notes = data.Notes
		customer.UpdatedByID = &userID
		if err := uow.Customers().Update(customer); err != nil {
			return err
		}
		if err := syncContacts(uow, customer.Record(), data.Contacts); err != nil {
			return err
		}
		if data.Addresses != nil {
			if err := syncAddresses(uow, customer.Record(), data.Addresses); err != nil {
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

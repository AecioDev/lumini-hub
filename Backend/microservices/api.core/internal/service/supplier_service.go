package service

import (
	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/api.core/internal/validator"
	"lumini-hub/common/utils"
)

// SupplierService gerencia operações de negócios relacionadas a fornecedores
type SupplierService struct {
	uow repository.UnitOfWork
}

// NewSupplierService cria um novo serviço de fornecedores recebendo o Unit of Work
func NewSupplierService(uow repository.UnitOfWork) *SupplierService {
	return &SupplierService{uow: uow}
}

// GetSuppliers retorna uma lista paginada de fornecedores (legada via GET)
func (s *SupplierService) GetSuppliers(pagination *utils.Pagination) (*domain.ApiSupplierListPaginated, error) {
	// Utiliza o FindByFilter genérico sem filtros para obter todos paginados
	suppliers, err := s.uow.Suppliers().FindByFilter(domain.SupplierFilterRequest{}, pagination)
	if err != nil {
		return nil, err
	}

	supplierDTOs := make([]domain.ApiSupplier, 0, len(suppliers))
	for _, supplier := range suppliers {
		supplierDTOs = append(supplierDTOs, domain.ApiSupplierFromModel(supplier))
	}

	return &domain.ApiSupplierListPaginated{
		Supplier:   supplierDTOs,
		Pagination: *utils.ApiPaginationFromModel(pagination),
	}, nil
}

// GetSuppliersByFilter retorna fornecedores com filtros avançados e paginação (PostFilter)
func (s *SupplierService) GetSuppliersByFilter(filter domain.SupplierFilterRequest) (*domain.ApiSupplierListPaginated, error) {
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

	suppliers, err := s.uow.Suppliers().FindByFilter(filter, &pagination)
	if err != nil {
		return nil, err
	}

	supplierDTOs := make([]domain.ApiSupplier, 0, len(suppliers))
	for _, supplier := range suppliers {
		supplierDTOs = append(supplierDTOs, domain.ApiSupplierFromModel(supplier))
	}

	return &domain.ApiSupplierListPaginated{
		Supplier:   supplierDTOs,
		Pagination: *utils.ApiPaginationFromModel(&pagination),
	}, nil
}

// GetSupplierByID busca um fornecedor pelo ID
func (s *SupplierService) GetSupplierByID(id uint) (*domain.ApiSupplierDetail, error) {
	supplier, err := s.uow.Suppliers().FindByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, utils.ErrNotFound
	}

	supplierDetailDTO := domain.ApiSupplierDetailFromModel(*supplier)
	return &supplierDetailDTO, nil
}

// CreateSupplier cria um novo fornecedor com os seus contatos e endereços, tudo na mesma transação. Devolve
// o mesmo DTO da consulta por ID, que é o que a auditoria compara.
func (s *SupplierService) CreateSupplier(req domain.CreateSupplierRequest, userID uint) (*domain.ApiSupplierDetail, error) {
	data := validator.NormalizePerson(domain.PersonData(req))

	var saved *domain.Supplier
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := validator.NewSupplierValidator(uow).ValidateForCreation(data); err != nil {
			return err
		}

		supplier := domain.Supplier{
			FirstName:      data.FirstName,
			LastName:       data.LastName,
			PersonType:     data.PersonType,
			DocumentNumber: data.DocumentNumber,
			CompanyName:    data.CompanyName,
			Notes:          data.Notes,
			CreatedByID:    &userID,
			IsActive:       true,
		}
		if err := uow.Suppliers().Create(&supplier); err != nil {
			return err
		}
		if err := syncContacts(uow, supplier.Record(), data.Contacts); err != nil {
			return err
		}
		if err := syncAddresses(uow, supplier.Record(), data.Addresses); err != nil {
			return err
		}

		var err error
		saved, err = findSupplierOrNotFound(uow, supplier.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	supplierDTO := domain.ApiSupplierDetailFromModel(*saved)
	return &supplierDTO, nil
}

// UpdateSupplier atualiza um fornecedor e substitui as suas listas de contatos e endereços, tudo na mesma
// transação. Sem `addresses` na requisição (nil), os endereços ficam como estão.
func (s *SupplierService) UpdateSupplier(id uint, req domain.UpdateSupplierRequest, userID uint) (*domain.ApiSupplierDetail, error) {
	data := validator.NormalizePerson(domain.PersonData(req))

	var saved *domain.Supplier
	err := s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := uow.Suppliers().LockByID(id); err != nil {
			return err
		}
		supplier, err := uow.Suppliers().FindByID(id)
		if err != nil {
			return err
		}
		if err := validator.NewSupplierValidator(uow).ValidateForUpdate(supplier, data); err != nil {
			return err
		}

		supplier.FirstName = data.FirstName
		supplier.LastName = data.LastName
		supplier.PersonType = data.PersonType
		supplier.DocumentNumber = data.DocumentNumber
		supplier.CompanyName = data.CompanyName
		supplier.IsActive = data.IsActive
		supplier.Notes = data.Notes
		supplier.UpdatedByID = &userID
		if err := uow.Suppliers().Update(supplier); err != nil {
			return err
		}
		if err := syncContacts(uow, supplier.Record(), data.Contacts); err != nil {
			return err
		}
		if data.Addresses != nil {
			if err := syncAddresses(uow, supplier.Record(), data.Addresses); err != nil {
				return err
			}
		}

		saved, err = findSupplierOrNotFound(uow, id)
		return err
	})
	if err != nil {
		return nil, err
	}

	supplierDTO := domain.ApiSupplierDetailFromModel(*saved)
	return &supplierDTO, nil
}

// findSupplierOrNotFound busca o fornecedor com contatos, endereços e cidades; inexistente é ErrNotFound
func findSupplierOrNotFound(uow repository.UnitOfWork, id uint) (*domain.Supplier, error) {
	supplier, err := uow.Suppliers().FindByID(id)
	if err != nil {
		return nil, err
	}
	if supplier == nil {
		return nil, utils.ErrNotFound
	}
	return supplier, nil
}

// DeleteSupplier exclui (soft delete) um fornecedor com os seus contatos e endereços, na mesma
// transação.
func (s *SupplierService) DeleteSupplier(id uint) error {
	return s.uow.Execute(func(uow repository.UnitOfWork) error {
		if err := uow.Suppliers().LockByID(id); err != nil {
			return err
		}
		if _, err := findSupplierOrNotFound(uow, id); err != nil {
			return err
		}
		if err := uow.Contacts().DeleteBySupplierID(id); err != nil {
			return err
		}
		if err := uow.Addresses().DeleteBySupplierID(id); err != nil {
			return err
		}
		return uow.Suppliers().Delete(id)
	})
}

package repository

import (
	"lumini-hub/api.core/internal/domain"
	commonrepo "lumini-hub/common/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AddressRepository define as operações de acesso a dados para endereços
type AddressRepository interface {
	commonrepo.Repository[domain.Address]
	DeleteByCustomerID(customerID uint) error
	DeleteBySupplierID(supplierID uint) error
}

// GormAddressRepository implementa AddressRepository usando GORM e Generics
type GormAddressRepository struct {
	*commonrepo.GormRepository[domain.Address]
}

// NewAddressRepository cria um novo repository de endereços
func NewAddressRepository(db *gorm.DB) AddressRepository {
	return &GormAddressRepository{
		GormRepository: commonrepo.NewGormRepository[domain.Address](db),
	}
}

// Create grava só o endereço, sem tocar na cidade associada
func (r *GormAddressRepository) Create(address *domain.Address) error {
	return r.GetDB().Omit(clause.Associations).Create(address).Error
}

// Update grava só o endereço: com a cidade antiga carregada, o Save voltaria o city_id para ela
func (r *GormAddressRepository) Update(address *domain.Address) error {
	return r.GetDB().Omit(clause.Associations).Save(address).Error
}

// DeleteByCustomerID exclui (soft delete) todos os endereços de um cliente
func (r *GormAddressRepository) DeleteByCustomerID(customerID uint) error {
	return r.GetDB().Where("customer_id = ?", customerID).Delete(&domain.Address{}).Error
}

// DeleteBySupplierID exclui (soft delete) todos os endereços de um fornecedor
func (r *GormAddressRepository) DeleteBySupplierID(supplierID uint) error {
	return r.GetDB().Where("supplier_id = ?", supplierID).Delete(&domain.Address{}).Error
}

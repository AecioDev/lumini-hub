package repository

import (
	"lumini-hub/api.core/internal/domain"
	commonrepo "lumini-hub/common/repository"

	"gorm.io/gorm"
)

// MobileOwner é um celular já cadastrado e o cliente dono dele
type MobileOwner struct {
	Contact    string
	CustomerID uint
	FirstName  string
	LastName   string
}

// ContactRepository define as operações de acesso a dados para contatos
type ContactRepository interface {
	commonrepo.Repository[domain.Contact]
	FindMobileOwners(mobiles []string, exceptCustomerID uint) ([]MobileOwner, error)
	ReleaseMobiles(ids []uint) error
	DeleteByCustomerID(customerID uint) error
	DeleteBySupplierID(supplierID uint) error
}

// GormContactRepository implementa ContactRepository usando GORM e Generics
type GormContactRepository struct {
	*commonrepo.GormRepository[domain.Contact]
}

// NewContactRepository cria um novo repository de contatos
func NewContactRepository(db *gorm.DB) ContactRepository {
	return &GormContactRepository{
		GormRepository: commonrepo.NewGormRepository[domain.Contact](db),
	}
}

// FindMobileOwners devolve quais dos celulares informados já são de outro cliente (ativo ou inativo).
// Contatos de fornecedor não entram.
func (r *GormContactRepository) FindMobileOwners(mobiles []string, exceptCustomerID uint) ([]MobileOwner, error) {
	var owners []MobileOwner
	if len(mobiles) == 0 {
		return owners, nil
	}
	err := r.GetDB().Model(&domain.Contact{}).
		Select("contact.contact, contact.customer_id, customers.first_name, customers.last_name").
		Joins("JOIN customers ON customers.id = contact.customer_id").
		Where("contact.type = ? AND contact.contact IN ? AND contact.customer_id <> ?", domain.ContactTypeMobile, mobiles, exceptCustomerID).
		Scan(&owners).Error
	return owners, err
}

// ReleaseMobiles tira os contatos informados do índice único de celular, para que uma troca de números
// entre contatos do mesmo cliente não colida no meio da gravação. O tipo definitivo é gravado em
// seguida, na mesma transação.
func (r *GormContactRepository) ReleaseMobiles(ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	return r.GetDB().Model(&domain.Contact{}).Where("id IN ?", ids).Update("type", domain.ContactTypePhone).Error
}

// DeleteByCustomerID exclui (soft delete) todos os contatos de um cliente
func (r *GormContactRepository) DeleteByCustomerID(customerID uint) error {
	return r.GetDB().Where("customer_id = ?", customerID).Delete(&domain.Contact{}).Error
}

// DeleteBySupplierID exclui (soft delete) todos os contatos de um fornecedor
func (r *GormContactRepository) DeleteBySupplierID(supplierID uint) error {
	return r.GetDB().Where("supplier_id = ?", supplierID).Delete(&domain.Contact{}).Error
}

package domain

import (
	"time"

	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// Supplier representa um fornecedor
type Supplier struct {
	gorm.Model

	FirstName      string `gorm:"size:100;" json:"first_name"`
	LastName       string `gorm:"size:100;" json:"last_name"`
	PersonType     string `gorm:"default:F" json:"person_type"` // F: Física, J: Jurídica
	DocumentNumber string `gorm:"size:20;uniqueIndex:idx_suppliers_document_number,where:deleted_at IS NULL AND document_number <> ''" json:"document_number"` // CPF ou CNPJ, sem pontuação; vazio se não informado
	CompanyName    string `gorm:"size:100;" json:"company_name"`
	IsActive       bool   `gorm:"default:true" json:"is_active"`
	Notes          string `gorm:"size:255" json:"notes"`

	CreatedByID *uint `gorm:"column:created_by" json:"created_by"`
	UpdatedByID *uint `gorm:"column:updated_by" json:"updated_by"`

	// Relacionamentos
	Documents []Document `gorm:"foreignKey:SupplierID" json:"-"`
	Addresses []Address  `gorm:"foreignKey:SupplierID" json:"-"`
	Contacts  []Contact  `gorm:"foreignKey:SupplierID" json:"-"`
}

// TableName especifica o nome da tabela
func (Supplier) TableName() string {
	return "suppliers"
}

// CreateSupplierRequest representa os dados para criar um novo fornecedor
type CreateSupplierRequest struct {
	FirstName      string `json:"first_name" binding:"required,max=100"` // nome fantasia na pessoa jurídica
	LastName       string `json:"last_name" binding:"omitempty,max=100"`
	PersonType     string `json:"person_type" binding:"required,oneof=F J"`
	DocumentNumber string `json:"document_number" binding:"omitempty,max=20"` // CPF opcional (F), CNPJ obrigatório (J)
	CompanyName    string `json:"company_name" binding:"omitempty,max=100"`
	IsActive       bool   `json:"is_active"`
	Notes          string `json:"notes" binding:"omitempty,max=255"`

	Contacts  []ContactRequest `json:"contacts" binding:"required,dive"` // pelo menos um
	Addresses []AddressRequest `json:"addresses" binding:"omitempty,dive"`
}

// UpdateSupplierRequest representa os dados para atualizar um fornecedor
type UpdateSupplierRequest struct {
	FirstName      string `json:"first_name" binding:"required,max=100"` // nome fantasia na pessoa jurídica
	LastName       string `json:"last_name" binding:"omitempty,max=100"`
	PersonType     string `json:"person_type" binding:"required,oneof=F J"`
	DocumentNumber string `json:"document_number" binding:"omitempty,max=20"` // CPF opcional (F), CNPJ obrigatório (J)
	CompanyName    string `json:"company_name" binding:"omitempty,max=100"`
	// Sem `binding:"required"` de propósito: num bool, "required" recusa false e impediria desativar.
	IsActive bool   `json:"is_active"`
	Notes    string `json:"notes" binding:"omitempty,max=255"`

	// As listas enviadas substituem as atuais: item com id é atualizado, sem id é criado, e o que não
	// veio é excluído. Sem `addresses` no JSON, os endereços ficam como estão; lista vazia remove todos.
	Contacts  []ContactRequest `json:"contacts" binding:"required,dive"` // pelo menos um
	Addresses []AddressRequest `json:"addresses" binding:"omitempty,dive"`
}

// ApiSupplier representa os dados de fornecedor para exibição
type ApiSupplier struct {
	ID             uint       `json:"id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	PersonType     string     `json:"person_type"`
	DocumentNumber string     `json:"document_number"`
	CompanyName    string     `json:"company_name"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	Addresses      *[]ApiAddress `json:"addresses,omitempty"`
	Contacts       *[]ApiContact `json:"contacts,omitempty"`
}

// ApiSupplierDetail representa os dados detalhados de fornecedor para exibição
type ApiSupplierDetail struct {
	ID             uint       `json:"id"`
	FirstName      string     `json:"first_name"`
	LastName       string     `json:"last_name"`
	PersonType     string     `json:"person_type"`
	DocumentNumber string     `json:"document_number"`
	CompanyName    string     `json:"company_name"`
	IsActive       bool       `json:"is_active"`
	Notes          string     `json:"notes"`
	Addresses      *[]ApiAddress `json:"addresses,omitempty"`
	Contacts       *[]ApiContact `json:"contacts,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	CreatedBy      *ApiUser   `json:"created_by,omitempty"`
	UpdatedBy      *ApiUser   `json:"updated_by,omitempty"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ApiSupplierListPaginated representa uma lista paginada de fornecedores
type ApiSupplierListPaginated struct {
	Supplier   []ApiSupplier        `json:"data"`
	Pagination utils.ApiPagination `json:"pagination"`
}

// ApiSupplierFromModel converte um Supplier para ApiSupplier
func ApiSupplierFromModel(s Supplier) ApiSupplier {
	dto := ApiSupplier{
		ID:             s.ID,
		FirstName:      s.FirstName,
		LastName:       s.LastName,
		PersonType:     s.PersonType,
		DocumentNumber: s.DocumentNumber,
		CompanyName:    s.CompanyName,
		IsActive:       s.IsActive,
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}

	dto.Addresses = ApiAddressesFromModel(s.Addresses)
	dto.Contacts = ApiContactsFromModel(s.Contacts)

	return dto
}

// ApiSupplierDetailFromModel converte um Supplier para ApiSupplierDetail
func ApiSupplierDetailFromModel(s Supplier) ApiSupplierDetail {
	dto := ApiSupplierDetail{
		ID:             s.ID,
		FirstName:      s.FirstName,
		LastName:       s.LastName,
		PersonType:     s.PersonType,
		DocumentNumber: s.DocumentNumber,
		CompanyName:    s.CompanyName,
		IsActive:       s.IsActive,
		Notes:          s.Notes,
		CreatedAt:      s.CreatedAt,
		UpdatedAt:      s.UpdatedAt,
	}

	dto.Addresses = ApiAddressesFromModel(s.Addresses)
	dto.Contacts = ApiContactsFromModel(s.Contacts)

	if s.CreatedByID != nil && *s.CreatedByID > 0 {
		dto.CreatedBy = &ApiUser{
			ID: *s.CreatedByID,
		}
	}
	if s.UpdatedByID != nil && *s.UpdatedByID > 0 {
		dto.UpdatedBy = &ApiUser{
			ID: *s.UpdatedByID,
		}
	}

	return dto
}

// SupplierFilterRequest define os parâmetros para busca filtrada e paginada de fornecedores via HTTP POST
type SupplierFilterRequest struct {
	// Search procura o texto no nome, sobrenome, razão social, documento e contatos (com ou sem máscara).
	Search         string  `json:"search"`
	ID             *uint   `json:"id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	PersonType     string  `json:"person_type"`
	DocumentNumber string  `json:"document_number"`
	CompanyName    string  `json:"company_name"`
	IsActive       *bool   `json:"is_active"`

	PageNo         *int    `json:"page_no"`
	PageSize       *int    `json:"page_size"`
	OrderByColumn  string  `json:"order_by_column"`
	IsAsc          *bool   `json:"is_asc"`
}

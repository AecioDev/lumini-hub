package domain

import (
	"time"

	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// ApiUser representa uma estrutura mínima de usuário para compatibilidade com o frontend
type ApiUser struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

// Customer representa um cliente
type Customer struct {
	gorm.Model

	FirstName      string `gorm:"size:100" json:"first_name"`
	LastName       string `gorm:"size:100" json:"last_name"`
	PersonType     string `gorm:"default:F" json:"person_type"`          // F: Física, J: Jurídica
	DocumentNumber string `gorm:"size:20;uniqueIndex:idx_customers_document_number,where:deleted_at IS NULL AND document_number <> ''" json:"document_number"` // CPF ou CNPJ, sem pontuação; vazio se não informado
	CompanyName    string `gorm:"size:100" json:"company_name"`
	IsActive       bool   `gorm:"default:true" json:"is_active"`
	Notes          string `gorm:"size:255" json:"notes"`

	CreatedByID *uint `gorm:"column:created_by" json:"created_by_id"`
	UpdatedByID *uint `gorm:"column:updated_by" json:"updated_by_id"`

	// Relacionamentos (não retornados por padrão)
	Documents []Document `gorm:"foreignKey:CustomerID" json:"-"`
	Addresses []Address  `gorm:"foreignKey:CustomerID" json:"-"`
	Contacts  []Contact  `gorm:"foreignKey:CustomerID" json:"-"`
}

// TableName especifica o nome da tabela
func (Customer) TableName() string {
	return "customers"
}

// CreateCustomerRequest representa os dados para criar um novo cliente
type CreateCustomerRequest struct {
	FirstName      string `json:"first_name" binding:"required,max=100"`
	LastName       string `json:"last_name" binding:"omitempty,max=100"`
	PersonType     string `json:"person_type" binding:"required,oneof=F J"`
	DocumentNumber string `json:"document_number" binding:"omitempty,max=20"` // CPF opcional (F), CNPJ obrigatório (J)
	CompanyName    string `json:"company_name" binding:"omitempty,max=100"`
	IsActive       bool   `json:"is_active"`
	Notes          string `json:"notes" binding:"omitempty,max=255"`

	Contacts  []ContactRequest `json:"contacts" binding:"required,dive"` // pelo menos um
	Addresses []AddressRequest `json:"addresses" binding:"omitempty,dive"`
}

// UpdateCustomerRequest representa os dados para atualizar um cliente
type UpdateCustomerRequest struct {
	FirstName      string `json:"first_name" binding:"required,max=100"`
	LastName       string `json:"last_name" binding:"omitempty,max=100"`
	PersonType     string `json:"person_type" binding:"required,oneof=F J"`
	DocumentNumber string `json:"document_number" binding:"omitempty,max=20"` // CPF opcional (F), CNPJ obrigatório (J)
	CompanyName    string `json:"company_name" binding:"omitempty,max=100"`
	// Sem `binding:"required"` de propósito: num bool, "required" exige true
	// (zero value é false), o que impediria desativar um cliente via PUT.
	IsActive bool   `json:"is_active"`
	Notes    string `json:"notes" binding:"omitempty,max=255"`

	// As listas enviadas substituem as atuais: item com id é atualizado, sem id é criado, e o que não
	// veio é excluído. Sem `addresses` no JSON, os endereços ficam como estão; lista vazia remove todos.
	Contacts  []ContactRequest `json:"contacts" binding:"required,dive"` // pelo menos um
	Addresses []AddressRequest `json:"addresses" binding:"omitempty,dive"`
}

// ApiCustomer representa os dados de cliente para exibição
type ApiCustomer struct {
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

// ApiCustomerDetail representa os dados detalhados de cliente para exibição
type ApiCustomerDetail struct {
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

// ApiCustomerListPaginated representa uma lista paginada de clientes
type ApiCustomerListPaginated struct {
	Customer   []ApiCustomer        `json:"data"`
	Pagination utils.ApiPagination `json:"pagination"`
}

// ApiCustomerFromModel converte um Customer para ApiCustomer
func ApiCustomerFromModel(c Customer) ApiCustomer {
	dto := ApiCustomer{
		ID:             c.ID,
		FirstName:      c.FirstName,
		LastName:       c.LastName,
		PersonType:     c.PersonType,
		DocumentNumber: c.DocumentNumber,
		CompanyName:    c.CompanyName,
		IsActive:       c.IsActive,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}

	dto.Addresses = ApiAddressesFromModel(c.Addresses)
	dto.Contacts = ApiContactsFromModel(c.Contacts)

	return dto
}

// ApiCustomerDetailFromModel converte um Customer para ApiCustomerDetail
func ApiCustomerDetailFromModel(c Customer) ApiCustomerDetail {
	dto := ApiCustomerDetail{
		ID:             c.ID,
		FirstName:      c.FirstName,
		LastName:       c.LastName,
		PersonType:     c.PersonType,
		DocumentNumber: c.DocumentNumber,
		CompanyName:    c.CompanyName,
		IsActive:       c.IsActive,
		Notes:          c.Notes,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}

	dto.Addresses = ApiAddressesFromModel(c.Addresses)
	dto.Contacts = ApiContactsFromModel(c.Contacts)

	// Criar instâncias fictícias ou preenchidas apenas com ID para created_by/updated_by
	// já que o relacionamento de banco não existe mais de forma física (com preloads de User).
	// Em produção real, esses dados poderiam vir de uma consulta ao api.auth ou
	// o banco compartilhado pode ser lido caso queiramos fazer um query manual (não preload).
	// Por simplicidade e compatibilidade com o front-end, retornamos structs se os IDs forem válidos.
	if c.CreatedByID != nil && *c.CreatedByID > 0 {
		dto.CreatedBy = &ApiUser{
			ID: *c.CreatedByID,
		}
	}
	if c.UpdatedByID != nil && *c.UpdatedByID > 0 {
		dto.UpdatedBy = &ApiUser{
			ID: *c.UpdatedByID,
		}
	}

	return dto
}

// CustomerFilterRequest define os parâmetros para busca filtrada e paginada de clientes via HTTP POST
type CustomerFilterRequest struct {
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

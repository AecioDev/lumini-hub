package domain

import (
	"gorm.io/gorm"
)

// Tipos de contato aceitos.
const (
	ContactTypePhone  = "PHONE"  // telefone fixo: 10 dígitos, com DDD
	ContactTypeMobile = "MOBILE" // celular (WhatsApp): 11 dígitos, com DDD
	ContactTypeEmail  = "EMAIL"
)

// Contact é um contato de cliente ou de fornecedor. O celular é único entre os clientes não excluídos
// (idx_contact_customer_mobile); telefone fixo, e-mail e contatos de fornecedor podem repetir.
type Contact struct {
	gorm.Model

	CustomerID *uint `gorm:"index" json:"customer_id,omitempty"`
	SupplierID *uint `gorm:"index" json:"supplier_id,omitempty"`

	Type      string `gorm:"not null" json:"type"` // PHONE, MOBILE ou EMAIL
	Contact   string `gorm:"size:100;not null;uniqueIndex:idx_contact_customer_mobile,where:type = 'MOBILE' AND customer_id IS NOT NULL AND deleted_at IS NULL" json:"contact"`
	Name      string `gorm:"size:100" json:"name"` // Um nome para o contato, se for o caso
	IsPrimary bool   `gorm:"not null;default:false" json:"is_primary"`
}

// TableName especifica o nome da tabela
func (Contact) TableName() string {
	return "contact"
}

// ContactRequest é um contato enviado junto com o cliente ou fornecedor. Com `id`, atualiza o contato existente; sem,
// cria um novo. Aqui só o tamanho é conferido: as demais regras ficam no validador, que aponta
// o item da lista no nome do campo (ex.: contacts.0.contact).
type ContactRequest struct {
	ID        uint   `json:"id"`
	Type      string `json:"type" enums:"PHONE,MOBILE,EMAIL"`
	Contact   string `json:"contact" binding:"max=100"`
	Name      string `json:"name" binding:"max=100"`
	IsPrimary bool   `json:"is_primary"`
}

// ApiContact representa um contato para exibição
type ApiContact struct {
	ID        uint   `json:"id"`
	Type      string `json:"type"`
	Contact   string `json:"contact"`
	Name      string `json:"name"`
	IsPrimary bool   `json:"is_primary"`
}

// ApiContactsFromModel converte os contatos para exibição. Lista vazia devolve nil.
func ApiContactsFromModel(contacts []Contact) *[]ApiContact {
	if len(contacts) == 0 {
		return nil
	}
	dtos := make([]ApiContact, 0, len(contacts))
	for _, c := range contacts {
		dtos = append(dtos, ApiContact{ID: c.ID, Type: c.Type, Contact: c.Contact, Name: c.Name, IsPrimary: c.IsPrimary})
	}
	return &dtos
}

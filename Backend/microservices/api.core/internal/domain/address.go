package domain

import "gorm.io/gorm"

type Country struct {
	gorm.Model

	Name      string `gorm:"not null;unique" json:"name"`
	BacenCode string `gorm:"not null;unique" json:"bacen_code"` // Código Bacen do país
	PhoneCode string `gorm:"not null" json:"phone_code"`        // Código telefônico internacional
}

// TableName especifica o nome da tabela
func (Country) TableName() string {
	return "country"
}

type State struct {
	gorm.Model

	Name      string  `gorm:"not null;unique" json:"name"`
	UF        string  `gorm:"size:2;not null;unique" json:"uf"`    // Sigla do Estado (ex: SP, RJ)
	IBGECode  string  `gorm:"not null;unique" json:"ibge_code"`    // Código IBGE da UF
	CountryID uint    `gorm:"not null" json:"country_id"`          // Relacionamento com Country
	Country   Country `gorm:"foreignKey:CountryID" json:"country"` // Associação com o país
}

// TableName especifica o nome da tabela
func (State) TableName() string {
	return "state"
}

type City struct {
	gorm.Model

	Name     string `gorm:"size:100;not null" json:"name"`
	IBGECode string `gorm:"size:7;not null;uniqueIndex:idx_city_ibge_code,where:deleted_at IS NULL AND ibge_code <> ''" json:"ibge_code"` // Código IBGE da cidade; vazio se cadastrada à mão sem ele
	StateID  uint   `gorm:"not null" json:"state_id"`         // Relacionamento com State
	State    State  `gorm:"foreignKey:StateID" json:"state"`  // Associação com o estado
}

// TableName especifica o nome da tabela
func (City) TableName() string {
	return "city"
}

type Address struct {
	gorm.Model

	Street       string `gorm:"size:150;not null" json:"street"`
	Number       string `gorm:"size:20" json:"number"` // vazio: endereço sem número
	Neighborhood string `gorm:"size:100;not null" json:"neighborhood"`
	Complement   string `gorm:"size:100" json:"complement"`
	ZipCode      string `gorm:"not null;size:8" json:"zip_code"` // CEP com 8 dígitos
	CityID       uint   `gorm:"not null" json:"city_id"`         // Relacionamento com City
	City         City   `gorm:"foreignKey:CityID" json:"city"`   // Associação com a cidade
	IsPrimary    bool   `gorm:"not null;default:false" json:"is_primary"`

	CustomerID *uint `gorm:"index" json:"customer_id,omitempty"`
	SupplierID *uint `gorm:"index" json:"supplier_id,omitempty"`
}

// TableName especifica o nome da tabela
func (Address) TableName() string {
	return "address"
}

// AddressRequest é um endereço enviado junto com o cliente ou fornecedor. Com `id`, atualiza o endereço existente;
// sem, cria um novo. Aqui só o tamanho é conferido: as demais regras ficam no validador, que
// aponta o item da lista no nome do campo (ex.: addresses.0.street).
type AddressRequest struct {
	ID           uint   `json:"id"`
	Street       string `json:"street" binding:"max=150"`
	Number       string `json:"number" binding:"max=20"`
	Neighborhood string `json:"neighborhood" binding:"max=100"`
	Complement   string `json:"complement" binding:"max=100"`
	ZipCode      string `json:"zip_code" binding:"max=8"` // só dígitos
	CityID       uint   `json:"city_id"`
	IsPrimary    bool   `json:"is_primary"`
}

// ApiCity representa a cidade de um endereço para exibição
type ApiCity struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	IBGECode string `json:"ibge_code"`
	StateID  uint   `json:"state_id"`
	UF       string `json:"uf"`
}

// ApiCityFromModel converte uma cidade (com State carregado) para exibição
func ApiCityFromModel(c City) ApiCity {
	return ApiCity{ID: c.ID, Name: c.Name, IBGECode: c.IBGECode, StateID: c.StateID, UF: c.State.UF}
}

// ApiAddress representa um endereço para exibição
type ApiAddress struct {
	ID           uint    `json:"id"`
	Street       string  `json:"street"`
	Number       string  `json:"number"`
	Neighborhood string  `json:"neighborhood"`
	Complement   string  `json:"complement"`
	ZipCode      string  `json:"zip_code"`
	CityID       uint    `json:"city_id"`
	City         ApiCity `json:"city"`
	IsPrimary    bool    `json:"is_primary"`
}

// ApiAddressesFromModel converte os endereços (com City.State carregados) para exibição. Lista vazia
// devolve nil.
func ApiAddressesFromModel(addresses []Address) *[]ApiAddress {
	if len(addresses) == 0 {
		return nil
	}
	dtos := make([]ApiAddress, 0, len(addresses))
	for _, a := range addresses {
		dtos = append(dtos, ApiAddress{
			ID:           a.ID,
			Street:       a.Street,
			Number:       a.Number,
			Neighborhood: a.Neighborhood,
			Complement:   a.Complement,
			ZipCode:      a.ZipCode,
			CityID:       a.CityID,
			City:         ApiCityFromModel(a.City),
			IsPrimary:    a.IsPrimary,
		})
	}
	return &dtos
}

// ApiCep é o resultado da consulta de um CEP. Em cidade de CEP único, logradouro e bairro vêm vazios.
type ApiCep struct {
	ZipCode      string `json:"zip_code"`
	Street       string `json:"street"`
	Neighborhood string `json:"neighborhood"`
	CityID       uint   `json:"city_id"`
	CityName     string `json:"city_name"`
	UF           string `json:"uf"`
}

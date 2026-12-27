package domain

// O que clientes e fornecedores têm em comum. As regras compartilhadas (validador, gravação das listas)
// trabalham com estes tipos, e não com um dos dois cadastros.

// PersonData são os dados de criar e de editar um cliente ou fornecedor. Tem os mesmos campos, na mesma
// ordem, das requests dos dois cadastros, para a conversão direta: PersonData(req). Um campo novo em só
// uma delas deixa de compilar, de propósito.
type PersonData struct {
	FirstName      string
	LastName       string
	PersonType     string
	DocumentNumber string
	CompanyName    string
	IsActive       bool
	Notes          string
	Contacts       []ContactRequest
	Addresses      []AddressRequest
}

// PersonRecord é um cliente ou fornecedor como está no banco, com as suas listas. Só um entre CustomerID
// e SupplierID vem preenchido: é o dono gravado nos contatos e endereços.
type PersonRecord struct {
	ID         uint
	CustomerID *uint
	SupplierID *uint
	Contacts   []Contact
	Addresses  []Address
}

// Record devolve o que as regras comuns precisam saber do cliente
func (c Customer) Record() PersonRecord {
	return PersonRecord{ID: c.ID, CustomerID: &c.ID, Contacts: c.Contacts, Addresses: c.Addresses}
}

// Record devolve o que as regras comuns precisam saber do fornecedor
func (s Supplier) Record() PersonRecord {
	return PersonRecord{ID: s.ID, SupplierID: &s.ID, Contacts: s.Contacts, Addresses: s.Addresses}
}

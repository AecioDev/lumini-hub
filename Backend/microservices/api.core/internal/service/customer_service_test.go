package service

import (
	"errors"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/utils"
)

// Regras de negócio do Cliente. Precisam de Postgres: sem TEST_DATABASE_URL são ignoradas.

// umEmail é o contato mínimo dos testes que não tratam de contatos (e-mail pode repetir entre clientes).
var umEmail = []domain.ContactRequest{{Type: domain.ContactTypeEmail, Contact: "contato@exemplo.com"}}

func novoCliente(t *testing.T, s *CustomerService, nome, doc string) *domain.ApiCustomerDetail {
	t.Helper()
	c, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: nome, PersonType: "F", DocumentNumber: doc, Contacts: umEmail}, 1)
	if err != nil {
		t.Fatalf("criar cliente %q: %v", nome, err)
	}
	return c
}

func TestCliente_CriacaoGravaSoDigitosEAutor(t *testing.T) {
	s := NewCustomerService(newTestUow(t))

	c, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Maria", PersonType: "F", DocumentNumber: "123.456.789-09", Contacts: umEmail}, 7)
	if err != nil {
		t.Fatalf("criar: %v", err)
	}
	if c.DocumentNumber != "12345678909" {
		t.Errorf("documento gravado = %q, quer só os dígitos 12345678909", c.DocumentNumber)
	}
	if !c.IsActive {
		t.Error("cliente novo deveria nascer ativo")
	}
	detalhe, err := s.GetCustomerByID(c.ID)
	if err != nil {
		t.Fatalf("buscar: %v", err)
	}
	if detalhe.CreatedBy == nil || detalhe.CreatedBy.ID != 7 {
		t.Errorf("CreatedBy = %+v, quer o usuário 7", detalhe.CreatedBy)
	}
}

func TestCliente_DocumentoDuplicadoComOuSemMascara(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	novoCliente(t, s, "Maria", "123.456.789-09")

	for _, repetido := range []string{"12345678909", "123.456.789-09"} {
		_, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Outra", PersonType: "F", DocumentNumber: repetido, Contacts: umEmail}, 1)
		exigeErroNoCampo(t, err, "document_number")
	}
}

// Na pessoa física o mínimo de 3 letras vale para o nome completo; na jurídica, para o nome fantasia.
func TestCliente_NomeMuitoCurto(t *testing.T) {
	s := NewCustomerService(newTestUow(t))

	for _, req := range []domain.CreateCustomerRequest{
		{FirstName: "Jó", PersonType: "F"}, // 3 bytes, mas 2 letras
		{FirstName: "   ", LastName: "Silva", PersonType: "F"},
		{FirstName: "   ", PersonType: "J", DocumentNumber: "11222333000181"},
		{FirstName: "Al", LastName: "Comercial", PersonType: "J", DocumentNumber: "11222333000181"},
	} {
		req.Contacts = umEmail
		_, err := s.CreateCustomer(req, 1)
		exigeErroNoCampo(t, err, "first_name")
	}

	c, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Bo", LastName: "Li", PersonType: "F", Contacts: umEmail}, 1)
	if err != nil || c.FirstName != "Bo" || c.LastName != "Li" {
		t.Errorf("Bo Li deveria ser aceito: %+v, %v", c, err)
	}
}

func TestCliente_FormatoDosNomes(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	contato := func(nome string) []domain.ContactRequest {
		return []domain.ContactRequest{{Type: domain.ContactTypeEmail, Contact: "a@exemplo.com", Name: nome}}
	}

	c, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "MARIA", LastName: "DA  SILVA", PersonType: "F", Contacts: contato("JOÃO D'ÁVILA")}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.FirstName != "Maria" || c.LastName != "da Silva" || (*c.Contacts)[0].Name != "João D'Ávila" {
		t.Errorf("criado = %q %q, contato %q", c.FirstName, c.LastName, (*c.Contacts)[0].Name)
	}
	c, err = s.UpdateCustomer(c.ID, domain.UpdateCustomerRequest{FirstName: "ronald", LastName: "McDonald", PersonType: "F", Contacts: contato("joão paulo ii")}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.FirstName != "Ronald" || c.LastName != "McDonald" || (*c.Contacts)[0].Name != "João Paulo II" {
		t.Errorf("editado = %q %q, contato %q", c.FirstName, c.LastName, (*c.Contacts)[0].Name)
	}

	// pessoa jurídica: só perde os espaços a mais
	c, err = s.CreateCustomer(domain.CreateCustomerRequest{FirstName: " JBS ", CompanyName: "JBS  COMERCIAL LTDA ", PersonType: "J", DocumentNumber: "11222333000181", Contacts: umEmail}, 1)
	if err != nil || c.FirstName != "JBS" || c.CompanyName != "JBS COMERCIAL LTDA" {
		t.Errorf("jurídica = %+v, %v", c, err)
	}
}

func TestCliente_Atualizacao(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	a := novoCliente(t, s, "Ana", "529.982.247-25")
	novoCliente(t, s, "Bia", "111.444.777-35")

	// manter o próprio documento (mascarado) não é duplicidade
	if _, err := s.UpdateCustomer(a.ID, domain.UpdateCustomerRequest{FirstName: "Ana Maria", DocumentNumber: "529.982.247-25", IsActive: true, PersonType: "F", Contacts: umEmail}, 1); err != nil {
		t.Fatalf("manter o próprio documento: %v", err)
	}
	// o de outro cliente é
	_, err := s.UpdateCustomer(a.ID, domain.UpdateCustomerRequest{FirstName: "Ana", DocumentNumber: "111.444.777-35", IsActive: true, PersonType: "F", Contacts: umEmail}, 1)
	exigeErroNoCampo(t, err, "document_number")

	_, err = s.UpdateCustomer(9999, domain.UpdateCustomerRequest{FirstName: "Fantasma", DocumentNumber: "123.456.789-09", IsActive: true, PersonType: "F", Contacts: umEmail}, 1)
	exigeErroNoCampo(t, err, "id")

	atualizado, err := s.UpdateCustomer(a.ID, domain.UpdateCustomerRequest{FirstName: "Ana Paula", DocumentNumber: "52998224725", IsActive: false, Notes: "inativa", PersonType: "F", Contacts: umEmail}, 1)
	if err != nil {
		t.Fatalf("atualizar: %v", err)
	}
	if atualizado.FirstName != "Ana Paula" || atualizado.IsActive {
		t.Errorf("atualizado = %+v, quer nome novo e inativo", atualizado)
	}
}

func TestCliente_Exclusao(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	c := novoCliente(t, s, "Ana", "529.982.247-25")

	if err := s.DeleteCustomer(c.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	if _, err := s.GetCustomerByID(c.ID); !errors.Is(err, utils.ErrNotFound) {
		t.Errorf("cliente excluído: erro = %v, quer ErrNotFound", err)
	}
	if err := s.DeleteCustomer(c.ID); !errors.Is(err, utils.ErrNotFound) {
		t.Errorf("excluir de novo: erro = %v, quer ErrNotFound", err)
	}
}

func TestCliente_BuscaFiltradaPaginadaEOrdenada(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	novoCliente(t, s, "Carlos", "123.456.789-09")
	novoCliente(t, s, "Alice", "529.982.247-25")
	juridica, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Beatriz", PersonType: "J", DocumentNumber: "11222333000181", CompanyName: "Beatriz Móveis", Contacts: umEmail}, 1)
	if err != nil {
		t.Fatalf("criar PJ: %v", err)
	}
	if _, err := s.UpdateCustomer(juridica.ID, domain.UpdateCustomerRequest{FirstName: "Beatriz", DocumentNumber: "11222333000181", CompanyName: "Beatriz Móveis", IsActive: false, PersonType: "J", Contacts: umEmail}, 1); err != nil {
		t.Fatalf("inativar: %v", err)
	}

	nomes := func(r *domain.ApiCustomerListPaginated) []string {
		var out []string
		for _, c := range r.Customer {
			out = append(out, c.FirstName)
		}
		return out
	}
	igual := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	boolPtr := func(b bool) *bool { return &b }
	intPtr := func(i int) *int { return &i }

	// sem filtro: o mais novo primeiro
	r, err := s.GetCustomersByFilter(domain.CustomerFilterRequest{})
	if err != nil {
		t.Fatalf("sem filtro: %v", err)
	}
	if got := nomes(r); !igual(got, []string{"Beatriz", "Alice", "Carlos"}) || r.Pagination.TotalRows != 3 {
		t.Errorf("sem filtro = %v (total %d)", got, r.Pagination.TotalRows)
	}

	// texto parcial, sem diferenciar maiúsculas
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{FirstName: "ARL"})
	if got := nomes(r); !igual(got, []string{"Carlos"}) {
		t.Errorf("first_name ARL = %v", got)
	}
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{PersonType: "J"})
	if got := nomes(r); !igual(got, []string{"Beatriz"}) {
		t.Errorf("person_type J = %v", got)
	}
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{IsActive: boolPtr(false)})
	if got := nomes(r); !igual(got, []string{"Beatriz"}) {
		t.Errorf("inativos = %v", got)
	}

	// ordenação pedida pelo cliente da API
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{OrderByColumn: "first_name", IsAsc: boolPtr(true)})
	if got := nomes(r); !igual(got, []string{"Alice", "Beatriz", "Carlos"}) {
		t.Errorf("ordenado por first_name asc = %v, quer [Alice Beatriz Carlos]", got)
	}
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{OrderByColumn: "first_name", IsAsc: boolPtr(false)})
	if got := nomes(r); !igual(got, []string{"Carlos", "Beatriz", "Alice"}) {
		t.Errorf("ordenado por first_name desc = %v, quer [Carlos Beatriz Alice]", got)
	}

	// paginação: o total é o da busca, não o da página
	r, _ = s.GetCustomersByFilter(domain.CustomerFilterRequest{OrderByColumn: "first_name", IsAsc: boolPtr(true), PageNo: intPtr(2), PageSize: intPtr(2)})
	if got := nomes(r); !igual(got, []string{"Carlos"}) || r.Pagination.TotalRows != 3 || r.Pagination.TotalPages != 2 {
		t.Errorf("página 2 de 2 = %v (total %d, páginas %d)", got, r.Pagination.TotalRows, r.Pagination.TotalPages)
	}

	// coluna desconhecida ou maliciosa cai na ordem padrão, sem erro
	r, err = s.GetCustomersByFilter(domain.CustomerFilterRequest{OrderByColumn: "id; DROP TABLE customers"})
	if err != nil || r.Pagination.TotalRows != 3 {
		t.Errorf("coluna inválida: erro = %v, total = %d", err, r.Pagination.TotalRows)
	}
}

// CFG-050: o documento de um cliente excluído volta a ficar livre (índice único parcial).
func TestCliente_RecadastroDepoisDaExclusao(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	antigo := novoCliente(t, s, "Ana", "529.982.247-25")
	if err := s.DeleteCustomer(antigo.ID); err != nil {
		t.Fatalf("excluir: %v", err)
	}
	novo, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Ana Nova", PersonType: "F", DocumentNumber: "529.982.247-25", Contacts: umEmail}, 1)
	if err != nil {
		t.Fatalf("recadastrar o documento de um cliente excluído: %v", err)
	}
	if novo.ID == antigo.ID {
		t.Error("o recadastro deveria gerar um registro novo")
	}
}

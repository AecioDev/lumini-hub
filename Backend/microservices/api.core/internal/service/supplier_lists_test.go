package service

import (
	"errors"
	"strings"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/common/dbversion"
	"lumini-hub/common/utils"
)

// COM-001: fornecedor gravado junto com contatos e endereços. Precisam de Postgres.

func criarFornecedor(t *testing.T, s *SupplierService, req domain.CreateSupplierRequest) *domain.ApiSupplierDetail {
	t.Helper()
	f, err := s.CreateSupplier(req, 1)
	if err != nil {
		t.Fatalf("criar %q: %v", req.FirstName, err)
	}
	return f
}

func TestFornecedor_CadastroMinimoEDocumento(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)

	a := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: []domain.ContactRequest{celular("(67) 99999-8888")}, Notes: "liga à tarde"})
	if c := (*a.Contacts)[0]; c.Contact != "67999998888" || !c.IsPrimary || !a.IsActive {
		t.Errorf("criado = %+v, contato %+v: quer ativo, só dígitos e principal", a, c)
	}
	if d, err := s.GetSupplierByID(a.ID); err != nil || d.Notes != "liga à tarde" {
		t.Errorf("notes no detalhe = %+v, %v", d, err)
	}
	// outro fornecedor também sem documento
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Bia", PersonType: "F", Contacts: umEmail})

	_, err := s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Caio", PersonType: "F"}, 1)
	exigeErroNoCampo(t, err, "contacts")
	for _, tc := range []struct{ tipo, doc string }{
		{"J", ""}, {"J", "11.222.333/0001-82"}, {"J", "529.982.247-25"}, {"F", "11.222.333/0001-81"}, {"F", "111.111.111-11"},
	} {
		_, err := s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Loja", PersonType: tc.tipo, DocumentNumber: tc.doc, Contacts: umEmail}, 1)
		exigeErroNoCampo(t, err, "document_number")
	}

	letras := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Loja", PersonType: "J", DocumentNumber: "12.ABC.345/01DE-35", Contacts: umEmail})
	if letras.DocumentNumber != "12ABC34501DE35" {
		t.Errorf("CNPJ gravado = %q", letras.DocumentNumber)
	}
	_, err = s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Outra", PersonType: "J", DocumentNumber: "12abc34501de35", Contacts: umEmail}, 1)
	exigeErroNoCampo(t, err, "document_number")

	// o mesmo documento num cliente e num fornecedor
	novoCliente(t, NewCustomerService(uow), "Ana", "529.982.247-25")
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", DocumentNumber: "529.982.247-25", Contacts: umEmail})
}

func TestFornecedor_CelularPodeRepetir(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)
	mesmo := []domain.ContactRequest{celular("67999998888")}
	criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Cliente", PersonType: "F", Contacts: mesmo})
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Marca A", PersonType: "F", Contacts: mesmo})
	b := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Marca B", PersonType: "F", Contacts: umEmail})
	if _, err := s.UpdateSupplier(b.ID, domain.UpdateSupplierRequest{FirstName: "Marca B", PersonType: "F", Contacts: mesmo}, 1); err != nil {
		t.Errorf("editar para um celular já usado: %v", err)
	}

	_, err := s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Marca C", PersonType: "F", Contacts: []domain.ContactRequest{celular("67988887777"), celular("(67) 98888-7777")}}, 1)
	exigeErroNoCampo(t, err, "contacts.1.contact")

	// e o cliente continua podendo usar o celular de um fornecedor
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Marca D", PersonType: "F", Contacts: []domain.ContactRequest{celular("67977776666")}})
	criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Outro", PersonType: "F", Contacts: []domain.ContactRequest{celular("67977776666")}})
}

func TestFornecedor_FormatoDosNomes(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)
	contato := []domain.ContactRequest{{Type: domain.ContactTypeEmail, Contact: "a@exemplo.com", Name: "JOÃO DA CRUZ"}}

	f := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "MARIA", LastName: "DA SILVA", PersonType: "F", Contacts: contato})
	if f.FirstName != "Maria" || f.LastName != "da Silva" || (*f.Contacts)[0].Name != "João da Cruz" {
		t.Errorf("criado = %q %q, contato %q", f.FirstName, f.LastName, (*f.Contacts)[0].Name)
	}
	f, err := s.UpdateSupplier(f.ID, domain.UpdateSupplierRequest{FirstName: "J.R.", LastName: "SOUZA", PersonType: "F", Contacts: contato}, 1)
	if err != nil || f.FirstName != "J.R." || f.LastName != "Souza" {
		t.Errorf("fornecedor com iniciais = %+v, %v", f, err)
	}
	c := criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "J.R. SOUZA", PersonType: "F", Contacts: umEmail})
	if c.FirstName != "J.R. Souza" {
		t.Errorf("cliente com iniciais = %q", c.FirstName)
	}

	f = criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: " JBS ", CompanyName: "JBS  COMERCIAL LTDA", PersonType: "J", DocumentNumber: "11222333000181", Contacts: umEmail})
	if f.FirstName != "JBS" || f.CompanyName != "JBS COMERCIAL LTDA" {
		t.Errorf("jurídica = %q, %q", f.FirstName, f.CompanyName)
	}

	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Bo", LastName: "Li", PersonType: "F", Contacts: umEmail})
	_, err = s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Jó", PersonType: "F", Contacts: umEmail}, 1)
	exigeErroNoCampo(t, err, "first_name")
}

func TestFornecedor_AtualizaListas(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)
	cidade := novaCidade(t, uow)
	outro := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Outro", PersonType: "F", Contacts: umEmail, Addresses: []domain.AddressRequest{endereco("Rua X", cidade)}})
	cliente := criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Cliente", PersonType: "F", Contacts: umEmail, Addresses: []domain.AddressRequest{endereco("Rua Y", cidade)}})
	f := criarFornecedor(t, s, domain.CreateSupplierRequest{
		FirstName: "Ana", PersonType: "F",
		Contacts:  []domain.ContactRequest{celular("67911111111"), celular("67922222222"), umEmail[0]},
		Addresses: []domain.AddressRequest{endereco("Rua A", cidade), endereco("Rua B", cidade)},
	})
	ct, ad := *f.Contacts, *f.Addresses
	if !ct[0].IsPrimary || ct[1].IsPrimary || !ad[0].IsPrimary || ad[1].IsPrimary || ad[0].City.UF != "MS" {
		t.Fatalf("o primeiro de cada lista deveria ser o principal: %+v %+v", ct, ad)
	}
	put := func(contacts []domain.ContactRequest, addresses []domain.AddressRequest) (*domain.ApiSupplierDetail, error) {
		return s.UpdateSupplier(f.ID, domain.UpdateSupplierRequest{FirstName: "Ana", PersonType: "F", IsActive: true, Contacts: contacts, Addresses: addresses}, 9)
	}

	// itens de outro fornecedor ou de um cliente
	for _, id := range []uint{(*outro.Contacts)[0].ID, (*cliente.Contacts)[0].ID} {
		alheio := umEmail[0]
		alheio.ID = id
		_, err := put([]domain.ContactRequest{alheio}, nil)
		if msg := exigeErroNoCampo(t, err, "contacts.0.id"); msg != "este contato não pertence a este fornecedor" {
			t.Errorf("mensagem = %q", msg)
		}
	}
	for _, id := range []uint{(*outro.Addresses)[0].ID, (*cliente.Addresses)[0].ID} {
		alheio := endereco("Rua Z", cidade)
		alheio.ID = id
		_, err := put(umEmail, []domain.AddressRequest{endereco("Rua A", cidade), alheio})
		exigeErroNoCampo(t, err, "addresses.1.id")
	}
	_, err := put(umEmail, []domain.AddressRequest{endereco("Rua A", cidade), endereco(" ", cidade)})
	exigeErroNoCampo(t, err, "addresses.1.street")
	_, err = put([]domain.ContactRequest{{Type: "EMAIL", Contact: "a@b.com", IsPrimary: true}, {Type: "EMAIL", Contact: "c@d.com", IsPrimary: true}}, nil)
	exigeErroNoCampo(t, err, "contacts")

	// altera um contato, remove os outros dois e cria um; sem addresses, os endereços ficam
	muda := celular("67933333333")
	muda.ID = ct[1].ID
	got, err := put([]domain.ContactRequest{muda, {Type: domain.ContactTypePhone, Contact: "(67) 3333-4444", IsPrimary: true}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	novos := *got.Contacts
	if len(novos) != 2 || novos[0].ID != ct[1].ID || novos[0].Contact != "67933333333" || novos[0].IsPrimary || novos[1].Contact != "6733334444" || !novos[1].IsPrimary {
		t.Errorf("contatos = %+v", novos)
	}
	if got.Addresses == nil || len(*got.Addresses) != 2 || got.UpdatedBy == nil || got.UpdatedBy.ID != 9 {
		t.Errorf("quer os 2 endereços de antes e o autor 9: %+v", got)
	}

	mudaRua := endereco("Rua B nova", cidade)
	mudaRua.ID = ad[1].ID
	got, err = put(umEmail, []domain.AddressRequest{mudaRua, endereco("Rua C", cidade)})
	if err != nil {
		t.Fatal(err)
	}
	if fim := *got.Addresses; len(fim) != 2 || fim[0].ID != ad[1].ID || fim[0].Street != "Rua B nova" || fim[1].Street != "Rua C" {
		t.Errorf("endereços = %+v", fim)
	}
	if got, err = put(umEmail, []domain.AddressRequest{}); err != nil || got.Addresses != nil {
		t.Errorf("lista vazia deveria remover todos: %+v, %v", got, err)
	}

	// nada disso tocou nos itens dos outros cadastros
	if o, _ := s.GetSupplierByID(outro.ID); len(*o.Contacts) != 1 || len(*o.Addresses) != 1 {
		t.Errorf("outro fornecedor = %+v", o)
	}
	if c, _ := NewCustomerService(uow).GetCustomerByID(cliente.ID); len(*c.Contacts) != 1 || len(*c.Addresses) != 1 {
		t.Errorf("cliente = %+v", c)
	}
}

// Uma falha do banco no meio da gravação (aqui, provocada por um gatilho) desfaz tudo.
func TestFornecedor_FalhaNoMeioDesfazTudo(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)
	enderecos := []domain.AddressRequest{endereco("Rua A", novaCidade(t, uow))}
	f := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail})
	for _, ddl := range []string{
		`CREATE FUNCTION recusa() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'falha provocada'; END $$ LANGUAGE plpgsql`,
		`CREATE TRIGGER recusa BEFORE INSERT ON address FOR EACH ROW EXECUTE FUNCTION recusa()`,
	} {
		if err := uow.GetDB().Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}

	if _, err := s.UpdateSupplier(f.ID, domain.UpdateSupplierRequest{FirstName: "Mudou", PersonType: "F", Contacts: []domain.ContactRequest{celular("67999998888")}, Addresses: enderecos}, 1); err == nil {
		t.Fatal("a atualização deveria falhar")
	}
	if _, err := s.CreateSupplier(domain.CreateSupplierRequest{FirstName: "Novo", PersonType: "F", Contacts: umEmail, Addresses: enderecos}, 1); err == nil {
		t.Fatal("a criação deveria falhar")
	}
	igual, err := s.GetSupplierByID(f.ID)
	if err != nil || igual.FirstName != "Ana" || len(*igual.Contacts) != 1 || (*igual.Contacts)[0].Contact != "contato@exemplo.com" {
		t.Errorf("fornecedor depois da falha = %+v, %v", igual, err)
	}
	if r, _ := s.GetSuppliersByFilter(domain.SupplierFilterRequest{}); r.Pagination.TotalRows != 1 {
		t.Errorf("fornecedores = %d, quer 1", r.Pagination.TotalRows)
	}
}

// O cliente e o fornecedor têm o mesmo ID de propósito: a exclusão de um não pode levar os itens do outro.
func TestFornecedor_ExclusaoLevaSoOsSeusItens(t *testing.T) {
	uow := newTestUow(t)
	s, clientes := NewSupplierService(uow), NewCustomerService(uow)
	enderecos := []domain.AddressRequest{endereco("Rua A", novaCidade(t, uow))}
	f := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail, Addresses: enderecos})
	c := criar(t, clientes, domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail, Addresses: enderecos})
	if f.ID != c.ID {
		t.Fatalf("o teste precisa de IDs iguais: %d e %d", f.ID, c.ID)
	}

	if err := s.DeleteSupplier(f.ID); err != nil {
		t.Fatal(err)
	}
	contatos, _ := uow.Contacts().FindAll()
	ends, _ := uow.Addresses().FindAll()
	if len(contatos) != 1 || contatos[0].CustomerID == nil || len(ends) != 1 || ends[0].CustomerID == nil {
		t.Errorf("deveriam sobrar só os itens do cliente: %+v %+v", contatos, ends)
	}

	outro := criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Bia", PersonType: "F", Contacts: umEmail, Addresses: enderecos})
	if err := clientes.DeleteCustomer(c.ID); err != nil {
		t.Fatal(err)
	}
	if o, err := s.GetSupplierByID(outro.ID); err != nil || o.Contacts == nil || o.Addresses == nil {
		t.Errorf("excluir o cliente tocou no fornecedor: %+v, %v", o, err)
	}
	if err := s.DeleteSupplier(f.ID); !errors.Is(err, utils.ErrNotFound) {
		t.Errorf("excluir de novo: %v", err)
	}
}

func TestFornecedor_BuscaLivre(t *testing.T) {
	uow := newTestUow(t)
	s := NewSupplierService(uow)
	// cliente com o mesmo ID do primeiro fornecedor: os contatos dele não podem aparecer na busca
	criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Cliente", PersonType: "F", Contacts: []domain.ContactRequest{celular("67955554444")}})
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "João", LastName: "Silva", PersonType: "F", DocumentNumber: "52998224725",
		Contacts: []domain.ContactRequest{celular("67999998888"), {Type: domain.ContactTypePhone, Contact: "6733334444"}, {Type: domain.ContactTypeEmail, Contact: "joao@exemplo.com"}}})
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Loja 1", CompanyName: "Alfa Móveis Ltda", PersonType: "J", DocumentNumber: "12ABC34501DE35", Contacts: umEmail})

	for termo, quer := range map[string]string{
		"":                   "João,Loja 1",
		"João Silva":         "João",
		"móveis":             "Loja 1",
		"529.982.247-25":     "João",
		"12.abc.345/01de-35": "Loja 1",
		"(67) 99999-8888":    "João",
		"3333-4444":          "João",
		"@exemplo.com":       "João,Loja 1", // sem repetir quem tem vários contatos
		"67955554444":        "",
		"%":                  "",
	} {
		asc := true
		r, err := s.GetSuppliersByFilter(domain.SupplierFilterRequest{Search: termo, OrderByColumn: "first_name", IsAsc: &asc})
		if err != nil {
			t.Fatalf("%q: %v", termo, err)
		}
		var nomes []string
		for _, f := range r.Supplier {
			nomes = append(nomes, f.FirstName)
		}
		if got := strings.Join(nomes, ","); got != quer || int(r.Pagination.TotalRows) != len(nomes) {
			t.Errorf("busca %q = %q (total %d), quer %q", termo, got, r.Pagination.TotalRows, quer)
		}
	}
	if r, _ := s.GetSuppliersByFilter(domain.SupplierFilterRequest{Search: "exemplo", PersonType: "J"}); len(r.Supplier) != 1 {
		t.Errorf("busca com person_type J = %+v", r.Supplier)
	}
}

// Banco que já existia, com o índice antigo: o AutoMigrate do api.core não muda a condição dele, e é a 0005
// que libera vários fornecedores sem documento.
func TestFornecedor_RegrasDepoisDasMigracoes(t *testing.T) {
	uow := newTestUow(t)
	for _, ddl := range []string{
		`DROP TABLE permissions`, // versão reduzida, sem as colunas da 0001
		`DROP INDEX idx_suppliers_document_number`,
		`CREATE UNIQUE INDEX idx_suppliers_document_number ON suppliers (document_number) WHERE deleted_at IS NULL`,
	} {
		if err := uow.GetDB().Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := dbversion.AutoMigrate(uow.GetDB(), &domain.Supplier{}); err != nil {
		t.Fatal(err)
	}
	if _, err := dbversion.ApplyMigrations(uow.GetDB()); err != nil {
		t.Fatalf("migrações: %v", err)
	}
	if err := dbversion.AutoMigrate(uow.GetDB(), &domain.Supplier{}); err != nil {
		t.Fatal(err)
	}
	s := NewSupplierService(uow)
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail})
	criarFornecedor(t, s, domain.CreateSupplierRequest{FirstName: "Bia", PersonType: "F", Contacts: umEmail})
}

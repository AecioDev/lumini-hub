package service

import (
	"errors"
	"strings"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/dbversion"
	"lumini-hub/common/utils"
)

// VND-001: cliente gravado junto com contatos e endereços. Precisam de Postgres.

func celular(numero string) domain.ContactRequest {
	return domain.ContactRequest{Type: domain.ContactTypeMobile, Contact: numero}
}

func novaCidade(t *testing.T, uow repository.UnitOfWork) uint {
	t.Helper()
	g := uow.Geography()
	country, err := g.EnsureCountry(domain.Country{Name: "Brasil", BacenCode: "1058", PhoneCode: "55"})
	if err != nil {
		t.Fatal(err)
	}
	state, err := g.EnsureState(domain.State{Name: "Mato Grosso do Sul", UF: "MS", IBGECode: "50", CountryID: country.ID})
	if err != nil {
		t.Fatal(err)
	}
	city, err := g.EnsureCity(domain.City{Name: "Campo Grande", IBGECode: "5002704", StateID: state.ID})
	if err != nil {
		t.Fatal(err)
	}
	return city.ID
}

func endereco(rua string, cityID uint) domain.AddressRequest {
	return domain.AddressRequest{Street: rua, Neighborhood: "Centro", ZipCode: "79002000", CityID: cityID}
}

func criar(t *testing.T, s *CustomerService, req domain.CreateCustomerRequest) *domain.ApiCustomerDetail {
	t.Helper()
	c, err := s.CreateCustomer(req, 1)
	if err != nil {
		t.Fatalf("criar %q: %v", req.FirstName, err)
	}
	return c
}

func TestCliente_CadastroMinimo(t *testing.T) {
	s := NewCustomerService(newTestUow(t))

	a := criar(t, s, domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: []domain.ContactRequest{celular("(67) 99999-8888")}})
	if c := (*a.Contacts)[0]; c.Contact != "67999998888" || !c.IsPrimary {
		t.Errorf("contato = %+v, quer só dígitos e principal", c)
	}
	// outro cliente também sem documento, só com e-mail
	criar(t, s, domain.CreateCustomerRequest{FirstName: "Bia", PersonType: "F", Contacts: umEmail, Notes: "liga à tarde"})

	_, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Caio", PersonType: "F"}, 1)
	exigeErroNoCampo(t, err, "contacts")
	_, err = s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Loja", PersonType: "J", Contacts: umEmail}, 1)
	exigeErroNoCampo(t, err, "document_number")
}

func TestCliente_NotesVoltaNoDetalhe(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	c := criar(t, s, domain.CreateCustomerRequest{FirstName: "Bia", PersonType: "F", Contacts: umEmail, Notes: "liga à tarde"})
	detalhe, err := s.GetCustomerByID(c.ID)
	if err != nil || detalhe.Notes != "liga à tarde" {
		t.Errorf("notes = %+v, %v", detalhe, err)
	}
}

func TestCliente_DocumentoInvalidoOuDoTipoErrado(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	for _, tc := range []struct{ tipo, doc string }{
		{"F", "529.982.247-24"}, {"F", "111.111.111-11"}, {"F", "11.222.333/0001-81"},
		{"J", "11.222.333/0001-82"}, {"J", "529.982.247-25"}, {"J", "12.ABC.345/01DE-36"},
	} {
		_, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Ana", PersonType: tc.tipo, DocumentNumber: tc.doc, Contacts: umEmail}, 1)
		exigeErroNoCampo(t, err, "document_number")
	}
}

func TestCliente_CNPJComLetras(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	c := criar(t, s, domain.CreateCustomerRequest{FirstName: "Loja", PersonType: "J", DocumentNumber: "12.abc.345/01de-35", Contacts: umEmail})
	if c.DocumentNumber != "12ABC34501DE35" {
		t.Errorf("gravado = %q", c.DocumentNumber)
	}
	for _, doc := range []string{"12ABC34501DE35", "12abc34501de35", "12.ABC.345/01DE-35"} {
		_, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Outra", PersonType: "J", DocumentNumber: doc, Contacts: umEmail}, 1)
		exigeErroNoCampo(t, err, "document_number")
	}
}

func TestCliente_FisicaViraJuridica(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	c := novoCliente(t, s, "Ana", "")
	got, err := s.UpdateCustomer(c.ID, domain.UpdateCustomerRequest{FirstName: "Loja da Ana", PersonType: "J", DocumentNumber: "11.222.333/0001-81", Contacts: umEmail}, 1)
	if err != nil || got.PersonType != "J" || got.IsActive {
		t.Errorf("atualizado = %+v, %v", got, err)
	}
}

func TestCliente_CelularUnicoEntreClientes(t *testing.T) {
	uow := newTestUow(t)
	s := NewCustomerService(uow)
	lista := []domain.ContactRequest{
		celular("67999998888"),
		{Type: domain.ContactTypePhone, Contact: "(67) 3333-4444"},
		{Type: domain.ContactTypeEmail, Contact: "casa@exemplo.com"},
	}
	joao := criar(t, s, domain.CreateCustomerRequest{FirstName: "João", LastName: "Silva", PersonType: "F", Contacts: lista})
	if _, err := s.UpdateCustomer(joao.ID, domain.UpdateCustomerRequest{FirstName: "João", LastName: "Silva", PersonType: "F", IsActive: false, Contacts: lista}, 1); err != nil {
		t.Fatalf("inativar reenviando os contatos sem id: %v", err)
	}

	// inativo ainda ocupa o celular, e a mensagem diz de quem é
	_, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Maria", PersonType: "F", Contacts: []domain.ContactRequest{celular("(67) 99999-8888")}}, 1)
	if msg := exigeErroNoCampo(t, err, "contacts.0.contact"); msg != "este celular já está no cadastro de João Silva (ID 1)" {
		t.Errorf("mensagem = %q", msg)
	}
	// telefone fixo e e-mail podem repetir
	criar(t, s, domain.CreateCustomerRequest{FirstName: "Maria", PersonType: "F", Contacts: lista[1:]})
	// o mesmo celular duas vezes na requisição
	_, err = s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Rui", PersonType: "F", Contacts: []domain.ContactRequest{celular("67988887777"), celular("(67) 98888-7777")}}, 1)
	exigeErroNoCampo(t, err, "contacts.1.contact")

	// fornecedor fica fora da regra
	fornecedor := novoFornecedor(t, NewSupplierService(uow), "Madeireira", "11222333000181")
	if err := uow.Contacts().Create(&domain.Contact{SupplierID: &fornecedor.ID, Type: domain.ContactTypeMobile, Contact: "67999998888"}); err != nil {
		t.Errorf("fornecedor com o celular de um cliente: %v", err)
	}

	// excluir libera o celular
	if err := s.DeleteCustomer(joao.ID); err != nil {
		t.Fatal(err)
	}
	criar(t, s, domain.CreateCustomerRequest{FirstName: "Pedro", PersonType: "F", Contacts: lista[:1]})
}

func TestCliente_ValidacaoDosItens(t *testing.T) {
	uow := newTestUow(t)
	s := NewCustomerService(uow)
	cidade := novaCidade(t, uow)
	outro := criar(t, s, domain.CreateCustomerRequest{FirstName: "Outro", PersonType: "F", Contacts: umEmail, Addresses: []domain.AddressRequest{endereco("Rua A", cidade)}})
	idContato, idEndereco := (*outro.Contacts)[0].ID, (*outro.Addresses)[0].ID

	fornecedor := novoFornecedor(t, NewSupplierService(uow), "Madeireira", "11222333000181")
	doFornecedor := domain.Contact{SupplierID: &fornecedor.ID, Type: domain.ContactTypeEmail, Contact: "f@exemplo.com"}
	if err := uow.Contacts().Create(&doFornecedor); err != nil {
		t.Fatal(err)
	}
	eu := novoCliente(t, s, "Ana", "")

	email := func(c domain.ContactRequest) domain.ContactRequest {
		c.Type, c.Contact = domain.ContactTypeEmail, "x@exemplo.com"
		return c
	}
	com := func(f func(*domain.AddressRequest)) domain.AddressRequest {
		a := endereco("Rua B", cidade)
		f(&a)
		return a
	}
	for _, tc := range []struct {
		campo     string
		contacts  []domain.ContactRequest
		addresses []domain.AddressRequest
	}{
		{"contacts.0.id", []domain.ContactRequest{email(domain.ContactRequest{ID: idContato})}, nil},
		{"contacts.0.id", []domain.ContactRequest{email(domain.ContactRequest{ID: doFornecedor.ID})}, nil},
		{"contacts", []domain.ContactRequest{}, nil},
		{"contacts", []domain.ContactRequest{email(domain.ContactRequest{IsPrimary: true}), email(domain.ContactRequest{IsPrimary: true})}, nil},
		{"contacts.0.type", []domain.ContactRequest{{Type: "FAX", Contact: "1"}}, nil},
		{"contacts.0.contact", []domain.ContactRequest{celular("6733334444")}, nil},
		{"contacts.0.contact", []domain.ContactRequest{{Type: domain.ContactTypePhone, Contact: "67999998888"}}, nil},
		{"contacts.0.contact", []domain.ContactRequest{{Type: domain.ContactTypeEmail, Contact: "sem-arroba"}}, nil},
		{"contacts.0.contact", []domain.ContactRequest{{Type: domain.ContactTypeEmail, Contact: "Ana <a@b.com>"}}, nil},
		{"addresses.0.id", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.ID = idEndereco })}},
		{"addresses.0.zip_code", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.ZipCode = "7900" })}},
		{"addresses.0.street", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.Street = "  " })}},
		{"addresses.0.neighborhood", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.Neighborhood = "" })}},
		{"addresses.0.city_id", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.CityID = 9999 })}},
		{"addresses.0.city_id", umEmail, []domain.AddressRequest{com(func(a *domain.AddressRequest) { a.CityID = 0 })}},
	} {
		_, err := s.UpdateCustomer(eu.ID, domain.UpdateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: tc.contacts, Addresses: tc.addresses}, 1)
		exigeErroNoCampo(t, err, tc.campo)
	}
}

func TestCliente_AtualizaListas(t *testing.T) {
	uow := newTestUow(t)
	s := NewCustomerService(uow)
	cidade := novaCidade(t, uow)
	c := criar(t, s, domain.CreateCustomerRequest{
		FirstName: "Ana", PersonType: "F",
		Contacts:  []domain.ContactRequest{celular("67911111111"), celular("67922222222"), celular("67933333333")},
		Addresses: []domain.AddressRequest{endereco("Rua A", cidade), endereco("Rua B", cidade)},
	})
	ct, ad := *c.Contacts, *c.Addresses
	if !ct[0].IsPrimary || ct[1].IsPrimary || !ad[0].IsPrimary || ad[1].IsPrimary {
		t.Fatalf("o primeiro de cada lista deveria ser o principal: %+v %+v", ct, ad)
	}
	if ad[0].City.UF != "MS" || ad[0].City.Name != "Campo Grande" {
		t.Errorf("cidade = %+v", ad[0].City)
	}

	put := func(contacts []domain.ContactRequest, addresses []domain.AddressRequest) *domain.ApiCustomerDetail {
		t.Helper()
		got, err := s.UpdateCustomer(c.ID, domain.UpdateCustomerRequest{FirstName: "Ana", PersonType: "F", IsActive: true, Contacts: contacts, Addresses: addresses}, 1)
		if err != nil {
			t.Fatalf("atualizar: %v", err)
		}
		return got
	}
	numeros := func(d *domain.ApiCustomerDetail) string {
		var out []string
		for _, c := range *d.Contacts {
			out = append(out, c.Contact)
		}
		return strings.Join(out, ",")
	}

	// 1 e 2 trocam de número entre si; o 3 sai e o número dele volta num item novo, agora principal
	troca1, troca2, volta := celular("67922222222"), celular("67911111111"), celular("67933333333")
	troca1.ID, troca2.ID, volta.IsPrimary = ct[0].ID, ct[1].ID, true
	got := put([]domain.ContactRequest{volta, troca1, troca2}, nil)
	if n := numeros(got); n != "67922222222,67911111111,67933333333" {
		t.Errorf("contatos = %s", n)
	}
	novos := *got.Contacts
	if novos[0].ID != ct[0].ID || novos[2].ID == ct[2].ID || novos[0].IsPrimary || !novos[2].IsPrimary {
		t.Errorf("contatos = %+v", novos)
	}
	// addresses ausente: ficam como estão
	if got.Addresses == nil || len(*got.Addresses) != 2 {
		t.Fatalf("endereços = %+v, quer os 2 de antes", got.Addresses)
	}

	// altera um (com outra cidade), remove o outro e cria um terceiro
	outraCidade, err := uow.Geography().EnsureCity(domain.City{Name: "Dourados", IBGECode: "5003702", StateID: ad[0].City.StateID})
	if err != nil {
		t.Fatal(err)
	}
	muda := endereco("Rua B nova", outraCidade.ID)
	muda.ID = ad[1].ID
	got = put([]domain.ContactRequest{volta}, []domain.AddressRequest{muda, endereco("Rua C", cidade)})
	fim := *got.Addresses
	if len(fim) != 2 || fim[0].ID != ad[1].ID || fim[0].Street != "Rua B nova" || fim[0].City.Name != "Dourados" || !fim[0].IsPrimary || fim[1].Street != "Rua C" {
		t.Errorf("endereços = %+v", fim)
	}
	if got = put([]domain.ContactRequest{volta}, []domain.AddressRequest{}); got.Addresses != nil {
		t.Errorf("lista vazia deveria remover todos: %+v", *got.Addresses)
	}
}

// Uma falha do banco no meio da gravação (aqui, provocada por um gatilho) desfaz tudo.
func TestCliente_FalhaNoMeioDesfazTudo(t *testing.T) {
	uow := newTestUow(t)
	s := NewCustomerService(uow)
	cidade := novaCidade(t, uow)
	c := novoCliente(t, s, "Ana", "")
	for _, ddl := range []string{
		`CREATE FUNCTION recusa() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'falha provocada'; END $$ LANGUAGE plpgsql`,
		`CREATE TRIGGER recusa BEFORE INSERT ON address FOR EACH ROW EXECUTE FUNCTION recusa()`,
	} {
		if err := uow.GetDB().Exec(ddl).Error; err != nil {
			t.Fatal(err)
		}
	}
	enderecos := []domain.AddressRequest{endereco("Rua A", cidade)}

	if _, err := s.UpdateCustomer(c.ID, domain.UpdateCustomerRequest{FirstName: "Mudou", PersonType: "F", Contacts: []domain.ContactRequest{celular("67999998888")}, Addresses: enderecos}, 1); err == nil {
		t.Fatal("a atualização deveria falhar")
	}
	if _, err := s.CreateCustomer(domain.CreateCustomerRequest{FirstName: "Novo", PersonType: "F", Contacts: umEmail, Addresses: enderecos}, 1); err == nil {
		t.Fatal("a criação deveria falhar")
	}

	igual, err := s.GetCustomerByID(c.ID)
	if err != nil || igual.FirstName != "Ana" || len(*igual.Contacts) != 1 || (*igual.Contacts)[0].Contact != "contato@exemplo.com" {
		t.Errorf("cliente depois da falha = %+v, %v", igual, err)
	}
	r, _ := s.GetCustomersByFilter(domain.CustomerFilterRequest{})
	if r.Pagination.TotalRows != 1 {
		t.Errorf("clientes = %d, quer 1", r.Pagination.TotalRows)
	}
}

func TestCliente_ExclusaoLevaContatosEEnderecos(t *testing.T) {
	uow := newTestUow(t)
	s := NewCustomerService(uow)
	req := domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail, Addresses: []domain.AddressRequest{endereco("Rua A", novaCidade(t, uow))}}
	a, b := criar(t, s, req), criar(t, s, req)
	if err := s.DeleteCustomer(a.ID); err != nil {
		t.Fatal(err)
	}
	contatos, _ := uow.Contacts().FindAll()
	enderecos, _ := uow.Addresses().FindAll()
	if len(contatos) != 1 || *contatos[0].CustomerID != b.ID || len(enderecos) != 1 || *enderecos[0].CustomerID != b.ID {
		t.Errorf("deveriam sobrar só os itens do outro cliente: %+v %+v", contatos, enderecos)
	}
	if _, err := s.GetCustomerByID(a.ID); !errors.Is(err, utils.ErrNotFound) {
		t.Errorf("erro = %v", err)
	}
}

func TestCliente_BuscaLivre(t *testing.T) {
	s := NewCustomerService(newTestUow(t))
	criar(t, s, domain.CreateCustomerRequest{FirstName: "João", LastName: "Silva", PersonType: "F", DocumentNumber: "52998224725",
		Contacts: []domain.ContactRequest{celular("67999998888"), {Type: domain.ContactTypePhone, Contact: "6733334444"}, {Type: domain.ContactTypeEmail, Contact: "joao@exemplo.com"}}})
	criar(t, s, domain.CreateCustomerRequest{FirstName: "Loja 1", CompanyName: "Alfa_Móveis Ltda", PersonType: "J", DocumentNumber: "12ABC34501DE35", Contacts: umEmail})
	criar(t, s, domain.CreateCustomerRequest{FirstName: "Rita", PersonType: "F", Contacts: []domain.ContactRequest{celular("67911110000")}})

	for termo, quer := range map[string]string{
		"":                   "João,Loja 1,Rita",
		"joã":                "João",
		"silv":               "João",
		"João Silva":         "João",
		"móveis":             "Loja 1",
		"529.982":            "João",
		"12.abc.345/01de-35": "Loja 1",
		"(67) 99999-8888":    "João",
		"3333-4444":          "João",
		"(67) 9":             "João,Rita",
		"@exemplo.com":       "João,Loja 1",
		"Loja 1":             "Loja 1", // o "1" não é procurado nos telefones
		"%":                  "",
		"a_m":                "Loja 1", // o _ é literal
		"--":                 "",       // vazio depois de normalizado: não traz todos
		"' OR 1=1 --":        "",
	} {
		asc := true
		r, err := s.GetCustomersByFilter(domain.CustomerFilterRequest{Search: termo, OrderByColumn: "first_name", IsAsc: &asc})
		if err != nil {
			t.Fatalf("%q: %v", termo, err)
		}
		var nomes []string
		for _, c := range r.Customer {
			nomes = append(nomes, c.FirstName)
		}
		if got := strings.Join(nomes, ","); got != quer || int(r.Pagination.TotalRows) != len(nomes) {
			t.Errorf("busca %q = %q (total %d), quer %q", termo, got, r.Pagination.TotalRows, quer)
		}
	}
	// combinada com os filtros que já existiam
	r, _ := s.GetCustomersByFilter(domain.CustomerFilterRequest{Search: "exemplo", PersonType: "J"})
	if len(r.Customer) != 1 || r.Customer[0].FirstName != "Loja 1" {
		t.Errorf("busca com person_type J = %+v", r.Customer)
	}
}

// Banco criado pelo AutoMigrate do api.core e só depois migrado: a 0003 roda e as regras seguem valendo.
func TestCliente_RegrasDepoisDasMigracoes(t *testing.T) {
	uow := newTestUow(t)
	if err := uow.GetDB().Exec(`DROP TABLE permissions`).Error; err != nil { // versão reduzida, sem as colunas da 0001
		t.Fatal(err)
	}
	if _, err := dbversion.ApplyMigrations(uow.GetDB()); err != nil {
		t.Fatalf("migrações: %v", err)
	}
	s := NewCustomerService(uow)
	novoCliente(t, s, "Ana", "")
	novoCliente(t, s, "Bia", "")
	dono := criar(t, s, domain.CreateCustomerRequest{FirstName: "Caio", PersonType: "F", Contacts: []domain.ContactRequest{celular("67999998888")}})
	outro := dono.ID - 1
	if err := uow.Contacts().Create(&domain.Contact{CustomerID: &outro, Type: domain.ContactTypeMobile, Contact: "67999998888"}); err == nil {
		t.Error("o índice deveria recusar o celular repetido entre clientes")
	}
}

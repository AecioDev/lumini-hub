package service

import (
	"context"
	"strings"
	"sync"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
)

// CFG-040: lista e cadastro à mão de cidades. Precisam de Postgres.

func cadastrar(t *testing.T, s *CityService, nome, uf, codigo string, querCriada bool) *domain.ApiCity {
	t.Helper()
	c, created, err := s.CreateCity(domain.CreateCityRequest{Name: nome, UF: uf, IBGECode: codigo})
	if err != nil {
		t.Fatalf("cadastrar %q/%s: %v", nome, uf, err)
	}
	if created != querCriada {
		t.Errorf("cadastrar %q/%s: criada = %v, quer %v", nome, uf, created, querCriada)
	}
	return c
}

func totalDeCidades(uow repository.UnitOfWork) int64 {
	var n int64
	uow.GetDB().Model(&domain.City{}).Count(&n)
	return n
}

func TestCidade_CadastroEMesmaCidade(t *testing.T) {
	uow := newTestUow(t)
	s := NewCityService(uow)

	sp := cadastrar(t, s, " SÃO  PAULO ", "sp", "", true)
	if sp.Name != "São Paulo" || sp.UF != "SP" || sp.IBGECode != "" || sp.ID == 0 || sp.StateID == 0 {
		t.Errorf("cidade = %+v", sp)
	}
	cadastrar(t, s, "santos", "SP", "", true) // outra sem código convive
	for _, nome := range []string{"sao paulo", "São Paulo", " SÃO  PAULO "} {
		if igual := cadastrar(t, s, nome, "SP", "", false); igual.ID != sp.ID || igual.UF != "SP" {
			t.Errorf("%q = %+v, quer a cidade %d", nome, igual, sp.ID)
		}
	}
	// a existente ganha o código que faltava, mas não troca um que já tem
	if c := cadastrar(t, s, "Sao Paulo", "SP", "3550308", false); c.ID != sp.ID || c.IBGECode != "3550308" {
		t.Errorf("código não completado: %+v", c)
	}
	if c := cadastrar(t, s, "São Paulo", "SP", "3500000", false); c.IBGECode != "3550308" {
		t.Errorf("código trocado: %+v", c)
	}
	// mesmo nome em outro estado é outra cidade
	if c := cadastrar(t, s, "São Paulo", "MG", "", true); c.ID == sp.ID || c.UF != "MG" {
		t.Errorf("outro estado = %+v", c)
	}
}

func TestCidade_DadosInvalidos(t *testing.T) {
	uow := newTestUow(t)
	s := NewCityService(uow)
	cadastrar(t, s, "Campo Grande", "MS", "5002704", true)

	for _, tc := range []struct{ nome, uf, codigo, campo string }{
		{"Dourados", "XX", "", "uf"},
		{" A  ", "MS", "", "name"},
		{"Dourados", "MS", "50037", "ibge_code"},
		{"Dourados", "MS", "50037AB", "ibge_code"},
		{"Dourados", "MS", "3550308", "ibge_code"}, // código de SP
		{"Dourados", "MS", "5002704", "ibge_code"}, // já é de Campo Grande
	} {
		_, _, err := s.CreateCity(domain.CreateCityRequest{Name: tc.nome, UF: tc.uf, IBGECode: tc.codigo})
		msg := exigeErroNoCampo(t, err, tc.campo)
		if tc.codigo == "5002704" && !strings.Contains(msg, "Campo Grande/MS") {
			t.Errorf("mensagem = %q, quer o nome da cidade dona do código", msg)
		}
	}
	if n := totalDeCidades(uow); n != 1 {
		t.Errorf("cidades = %d, quer 1", n)
	}
}

func TestCidade_CadastrosSimultaneos(t *testing.T) {
	uow := newTestUow(t)
	s := NewCityService(uow)
	srv, _ := viaCepFalso(t, 200, cepCampoGrande)
	cep := NewCepService(uow, srv.URL)

	// cadastro à mão e consulta de CEP da mesma cidade ao mesmo tempo, sem estado nem país cadastrados
	ids := make([]uint, 10)
	criadas := make([]bool, len(ids))
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if i%2 == 0 {
				c, created, err := s.CreateCity(domain.CreateCityRequest{Name: "CAMPO GRANDE", UF: "MS"})
				if err != nil {
					t.Errorf("cadastro %d: %v", i, err)
					return
				}
				ids[i], criadas[i] = c.ID, created
				return
			}
			r, err := cep.Lookup(context.Background(), "79002000")
			if err != nil {
				t.Errorf("CEP %d: %v", i, err)
				return
			}
			ids[i] = r.CityID
		}()
	}
	wg.Wait()

	total := 0
	for i, id := range ids {
		if id != ids[0] {
			t.Errorf("ids diferentes: %v", ids)
			break
		}
		if criadas[i] {
			total++
		}
	}
	if n := totalDeCidades(uow); n != 1 || total > 1 {
		t.Errorf("cidades = %d, criadas = %d; quer uma só", n, total)
	}
}

func TestCep_CompletaCidadeCadastradaAMao(t *testing.T) {
	uow := newTestUow(t)
	srv, _ := viaCepFalso(t, 200, cepCampoGrande)
	minha := cadastrar(t, NewCityService(uow), "campo grande", "MS", "", true)

	r, err := NewCepService(uow, srv.URL).Lookup(context.Background(), "79002000")
	if err != nil || r.CityID != minha.ID {
		t.Fatalf("resposta = %+v, %v; quer a cidade %d", r, err, minha.ID)
	}
	c, _ := uow.Geography().FindCityByIBGECode("5002704")
	if c == nil || c.ID != minha.ID || totalDeCidades(uow) != 1 {
		t.Errorf("cidade com o código = %+v", c)
	}
}

func TestCep_CorrigeCodigoNaCidadeErrada(t *testing.T) {
	uow := newTestUow(t)
	srv, _ := viaCepFalso(t, 200, cepCampoGrande)
	cidades := NewCityService(uow)
	errada := cadastrar(t, cidades, "Dourados", "MS", "5002704", true) // código de Campo Grande
	cliente := criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail,
		Addresses: []domain.AddressRequest{endereco("Rua A", errada.ID)}})

	r, err := NewCepService(uow, srv.URL).Lookup(context.Background(), "79002000")
	if err != nil || r.CityID == errada.ID || r.CityName != "Campo Grande" {
		t.Fatalf("resposta = %+v, %v", r, err)
	}
	depois, err := NewCustomerService(uow).GetCustomerByID(cliente.ID)
	if err != nil {
		t.Fatal(err)
	}
	if cidade := (*depois.Addresses)[0].City; cidade.ID != errada.ID || cidade.Name != "Dourados" || cidade.IBGECode != "" {
		t.Errorf("cidade do endereço = %+v, quer Dourados sem código", cidade)
	}
	// e o código certo já pode ser informado nela
	if c := cadastrar(t, cidades, "Dourados", "MS", "5003702", false); c.IBGECode != "5003702" {
		t.Errorf("Dourados = %+v", c)
	}
}

func TestCidade_Busca(t *testing.T) {
	uow := newTestUow(t)
	s := NewCityService(uow)
	for _, c := range [][2]string{{"São Paulo", "SP"}, {"Santos", "SP"}, {"São Paulo", "MG"}, {"Conceição", "SP"}, {"Campo Grande", "MS"}} {
		cadastrar(t, s, c[0], c[1], "", true)
	}
	intPtr := func(i int) *int { return &i }

	for _, tc := range []struct {
		filtro domain.CityFilterRequest
		quer   string
		total  int64
	}{
		{domain.CityFilterRequest{}, "Campo Grande/MS,Conceição/SP,Santos/SP,São Paulo/SP,São Paulo/MG", 5},
		{domain.CityFilterRequest{Search: "sao paulo"}, "São Paulo/SP,São Paulo/MG", 2},
		{domain.CityFilterRequest{Search: "SÃO", UF: "sp"}, "São Paulo/SP", 1},
		{domain.CityFilterRequest{Search: "CEICAO"}, "Conceição/SP", 1},
		{domain.CityFilterRequest{UF: "XX"}, "", 0},
		{domain.CityFilterRequest{Search: "%"}, "", 0},
		{domain.CityFilterRequest{Search: "' OR 1=1 --"}, "", 0},
		{domain.CityFilterRequest{PageNo: intPtr(2), PageSize: intPtr(2)}, "Santos/SP,São Paulo/SP", 5},
		{domain.CityFilterRequest{PageNo: intPtr(3), PageSize: intPtr(2)}, "São Paulo/MG", 5},
	} {
		r, err := s.GetCitiesByFilter(tc.filtro)
		if err != nil {
			t.Fatalf("%+v: %v", tc.filtro, err)
		}
		var nomes []string
		for _, c := range r.City {
			nomes = append(nomes, c.Name+"/"+c.UF)
		}
		if got := strings.Join(nomes, ","); got != tc.quer || r.Pagination.TotalRows != tc.total {
			t.Errorf("%+v = %q (total %d), quer %q (total %d)", tc.filtro, got, r.Pagination.TotalRows, tc.quer, tc.total)
		}
	}
}

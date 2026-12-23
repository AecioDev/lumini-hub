package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"lumini-hub/api.core/internal/domain"
)

// viaCepFalso responde sempre o mesmo corpo e guarda o último caminho pedido.
func viaCepFalso(t *testing.T, status int, corpo string) (*httptest.Server, *string) {
	t.Helper()
	caminho := new(string)
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		*caminho = r.URL.String()
		mu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(corpo))
	}))
	t.Cleanup(srv.Close)
	return srv, caminho
}

const cepCampoGrande = `{"cep":"79002-000","logradouro":"Avenida Afonso Pena","bairro":"Centro","localidade":"Campo Grande","uf":"MS","estado":"Mato Grosso do Sul","ibge":"5002704"}`

func TestCep_Erros(t *testing.T) {
	for _, tc := range []struct {
		nome, cep, corpo string
		status           int
		quer             error
	}{
		{"curto", "7900", "", 200, ErrCepInvalid},
		{"com letras", "7900200A", "", 200, ErrCepInvalid},
		{"inexistente (texto)", "99999999", `{"erro":"true"}`, 200, ErrCepNotFound},
		{"inexistente (booleano)", "99999999", `{"erro":true}`, 200, ErrCepNotFound},
		{"fora do ar", "79002000", "", 503, ErrCepUnavailable},
		{"resposta que não é JSON", "79002000", "<html>", 200, ErrCepUnavailable},
		{"resposta sem cidade", "79002000", "{}", 200, ErrCepUnavailable},
	} {
		srv, _ := viaCepFalso(t, tc.status, tc.corpo)
		if _, err := NewCepService(nil, srv.URL).Lookup(context.Background(), tc.cep); !errors.Is(err, tc.quer) {
			t.Errorf("%s: erro = %v, quer %v", tc.nome, err, tc.quer)
		}
	}
}

func TestCep_ServicoLento(t *testing.T) {
	libera := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-libera }))
	defer srv.Close()
	defer close(libera)

	s := NewCepService(nil, srv.URL)
	if s.client.Timeout != 5*time.Second {
		t.Errorf("timeout = %v, quer 5s", s.client.Timeout)
	}
	s.client.Timeout = 50 * time.Millisecond
	if _, err := s.Lookup(context.Background(), "79002000"); !errors.Is(err, ErrCepUnavailable) {
		t.Errorf("erro = %v, quer ErrCepUnavailable", err)
	}
}

func TestCep_CriaGeografiaUmaVezEServeNoEndereco(t *testing.T) {
	uow := newTestUow(t)
	srv, caminho := viaCepFalso(t, 200, cepCampoGrande)
	s := NewCepService(uow, srv.URL)

	// várias consultas ao mesmo tempo da mesma cidade ainda não cadastrada
	var wg sync.WaitGroup
	ids := make([]uint, 8)
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := s.Lookup(context.Background(), "79002-000")
			if err != nil {
				t.Errorf("consulta %d: %v", i, err)
				return
			}
			ids[i] = r.CityID
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if id == 0 || id != ids[0] {
			t.Fatalf("city_id diferentes: %v", ids)
		}
	}
	if *caminho != "/ws/79002000/json/" {
		t.Errorf("caminho pedido ao ViaCEP = %q", *caminho)
	}

	r, err := s.Lookup(context.Background(), "79002000")
	if err != nil {
		t.Fatal(err)
	}
	quer := domain.ApiCep{ZipCode: "79002000", Street: "Avenida Afonso Pena", Neighborhood: "Centro", CityID: ids[0], CityName: "Campo Grande", UF: "MS"}
	if *r != quer {
		t.Errorf("resposta = %+v, quer %+v", *r, quer)
	}
	for _, model := range []any{&domain.Country{}, &domain.State{}, &domain.City{}} {
		var n int64
		uow.GetDB().Model(model).Count(&n)
		if n != 1 {
			t.Errorf("%T: %d registros, quer 1", model, n)
		}
	}
	var state domain.State
	uow.GetDB().Preload("Country").First(&state)
	if state.IBGECode != "50" || state.UF != "MS" || state.Country.BacenCode != "1058" || state.Country.PhoneCode != "55" {
		t.Errorf("estado = %+v", state)
	}

	c := criar(t, NewCustomerService(uow), domain.CreateCustomerRequest{FirstName: "Ana", PersonType: "F", Contacts: umEmail, Addresses: []domain.AddressRequest{endereco("Rua A", r.CityID)}})
	if (*c.Addresses)[0].City.Name != "Campo Grande" {
		t.Errorf("endereço = %+v", *c.Addresses)
	}
}

func TestCep_CidadePequenaVemSemLogradouro(t *testing.T) {
	srv, _ := viaCepFalso(t, 200, `{"cep":"79420-000","logradouro":"","bairro":"","localidade":"Bandeirantes","uf":"MS","estado":"Mato Grosso do Sul","ibge":"5001508"}`)
	r, err := NewCepService(newTestUow(t), srv.URL).Lookup(context.Background(), "79420000")
	if err != nil || r.Street != "" || r.Neighborhood != "" || r.CityID == 0 {
		t.Errorf("resposta = %+v, %v", r, err)
	}
}

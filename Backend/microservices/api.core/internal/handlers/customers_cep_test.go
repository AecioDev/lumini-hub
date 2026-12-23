package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/testutil"

	"github.com/gin-gonic/gin"
)

func chamar(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

// Cada erro da consulta de CEP sai com o seu status e uma mensagem em português.
func TestGetCep_StatusDosErros(t *testing.T) {
	gin.SetMode(gin.TestMode)
	viaCep := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "99999999") {
			_, _ = w.Write([]byte(`{"erro":"true"}`))
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer viaCep.Close()

	router := gin.New()
	router.GET("/cep/:cep", NewCepHandler(nil, viaCep.URL).GetCep)
	for cep, quer := range map[string]struct {
		status int
		texto  string
	}{
		"123":       {http.StatusBadRequest, "informe os 8 números"},
		"99999-999": {http.StatusNotFound, "CEP não encontrado"},
		"79002000":  {http.StatusBadGateway, "indisponível"},
	} {
		rec := chamar(router, http.MethodGet, "/cep/"+cep, "")
		if rec.Code != quer.status || !strings.Contains(rec.Body.String(), quer.texto) {
			t.Errorf("CEP %s: %d %s, quer %d com %q", cep, rec.Code, rec.Body, quer.status, quer.texto)
		}
	}
}

// PUT com is_active false passando pela requisição inteira (bind, service e banco). Precisa de Postgres.
func TestUpdateCustomer_DesativaPeloPUT(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Country{}, &domain.State{}, &domain.City{}, &domain.Customer{}, &domain.Supplier{}, &domain.Address{}, &domain.Document{}, &domain.Contact{}); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	h := NewCustomerHandler(repository.NewUnitOfWork(db))
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("userID", uint(1)) })
	router.POST("/customers", h.CreateCustomer)
	router.PUT("/customers/:id", h.UpdateCustomer)

	corpo := func(active string) string {
		return `{"first_name":"Ana","person_type":"F","is_active":` + active + `,"contacts":[{"type":"EMAIL","contact":"a@b.com"}]}`
	}
	if rec := chamar(router, http.MethodPost, "/customers", corpo("true")); rec.Code != http.StatusCreated {
		t.Fatalf("criar: %d %s", rec.Code, rec.Body)
	}
	rec := chamar(router, http.MethodPut, "/customers/1", corpo("false"))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"is_active":false`) {
		t.Fatalf("desativar: %d %s", rec.Code, rec.Body)
	}
	var customer domain.Customer
	if err := db.First(&customer, 1).Error; err != nil || customer.IsActive {
		t.Errorf("no banco: is_active = %v, %v", customer.IsActive, err)
	}

	// sem contato: 400 apontando o campo contacts
	for _, contacts := range []string{"", `,"contacts":[]`} {
		rec = chamar(router, http.MethodPut, "/customers/1", `{"first_name":"Ana","person_type":"F"`+contacts+`}`)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"fieldErrors":{"contacts":`) {
			t.Errorf("sem contato (%s): %d %s", contacts, rec.Code, rec.Body)
		}
	}
}

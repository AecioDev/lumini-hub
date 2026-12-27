package handlers

import (
	"net/http"
	"strings"
	"testing"

	"lumini-hub/api.core/internal/domain"
	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/testutil"

	"github.com/gin-gonic/gin"
)

// Fornecedor passando pela requisição inteira (bind, service e banco). Precisa de Postgres.
func TestSupplier_PelaRequisicao(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Country{}, &domain.State{}, &domain.City{}, &domain.Customer{}, &domain.Supplier{}, &domain.Address{}, &domain.Document{}, &domain.Contact{}); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	h := NewSupplierHandler(repository.NewUnitOfWork(db))
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("userID", uint(7)) })
	router.POST("/suppliers", h.CreateSupplier)
	router.GET("/suppliers/:id", h.GetSupplier)
	router.PUT("/suppliers/:id", h.UpdateSupplier)
	router.DELETE("/suppliers/:id", h.DeleteSupplier)

	const contacts = `,"contacts":[{"type":"EMAIL","contact":"a@b.com"}]`
	const base = `{"first_name":"Ana","person_type":"F"`
	for _, tc := range []struct {
		method, path, body string
		status             int
		text               string
	}{
		{"POST", "/suppliers", base + `,"notes":"obs","is_active":false` + contacts + `}`, http.StatusCreated, `"is_active":true`}, // nasce ativo
		{"PUT", "/suppliers/1", base + `,"notes":"obs","is_active":false` + contacts + `}`, http.StatusOK, `"is_active":false`},
		{"GET", "/suppliers/1", "", http.StatusOK, `"notes":"obs"`},
		{"GET", "/suppliers/1", "", http.StatusOK, `"updated_by":{"id":7`},
		{"PUT", "/suppliers/1", base + `}`, http.StatusBadRequest, `"fieldErrors":{"contacts":`},
		{"PUT", "/suppliers/1", base + `,"contacts":[]}`, http.StatusBadRequest, `"fieldErrors":{"contacts":`},
		{"POST", "/suppliers", `{"first_name":"Ana","person_type":"X"` + contacts + `}`, http.StatusBadRequest, `"fieldErrors":{"person_type":`},
		{"POST", "/suppliers", `{"first_name":"Loja","person_type":"J"` + contacts + `}`, http.StatusBadRequest, `"fieldErrors":{"document_number":`},
		{"POST", "/suppliers", base + `,"contacts":[{"type":"EMAIL","contact":"ruim"}]}`, http.StatusBadRequest, `"fieldErrors":{"contacts.0.contact":`},
		{"PUT", "/suppliers/99", base + contacts + `}`, http.StatusBadRequest, `"fieldErrors":{"id":`}, // como no cliente
		{"GET", "/suppliers/99", "", http.StatusNotFound, "Fornecedor não encontrado"},
		{"DELETE", "/suppliers/99", "", http.StatusNotFound, "Fornecedor não encontrado"},
		{"DELETE", "/suppliers/1", "", http.StatusOK, ""},
	} {
		rec := chamar(router, tc.method, tc.path, tc.body)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.text) {
			t.Errorf("%s %s %s: %d %s, quer %d com %s", tc.method, tc.path, tc.body, rec.Code, rec.Body, tc.status, tc.text)
		}
	}
}

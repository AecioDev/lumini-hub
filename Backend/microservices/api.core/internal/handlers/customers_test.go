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

// VND-003: a edição grava o usuário da requisição em updated_by e não muda quem criou. Precisa de Postgres.
func TestCustomer_QuemCriouEQuemAlterou(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Country{}, &domain.State{}, &domain.City{}, &domain.Customer{}, &domain.Supplier{}, &domain.Address{}, &domain.Document{}, &domain.Contact{}); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	h := NewCustomerHandler(repository.NewUnitOfWork(db))
	usuario := uint(7)
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("userID", usuario) })
	router.POST("/customers", h.CreateCustomer)
	router.GET("/customers/:id", h.GetCustomer)
	router.PUT("/customers/:id", h.UpdateCustomer)

	const body = `{"first_name":"Ana","person_type":"F","is_active":true,"contacts":[{"type":"EMAIL","contact":"a@b.com"}]}`
	rec := chamar(router, "POST", "/customers", body)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"created_by":{"id":7`) || strings.Contains(rec.Body.String(), `"updated_by"`) {
		t.Fatalf("criar: %d %s", rec.Code, rec.Body)
	}

	usuario = 9
	for _, method := range []string{"PUT", "GET"} {
		rec := chamar(router, method, "/customers/1", body)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"created_by":{"id":7`) || !strings.Contains(rec.Body.String(), `"updated_by":{"id":9`) {
			t.Errorf("%s: %d %s, quer criado por 7 e alterado por 9", method, rec.Code, rec.Body)
		}
	}
}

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

// 201 ao criar, 200 quando já existe e 400 com o campo certo. Precisa de Postgres.
func TestCreateCity_Status(t *testing.T) {
	db := testutil.OpenTestDB(t)
	if err := db.AutoMigrate(&domain.Country{}, &domain.State{}, &domain.City{}); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	h := NewCityHandler(repository.NewUnitOfWork(db))
	router := gin.New()
	router.POST("/cities", h.CreateCity)
	router.POST("/cities/filter", h.PostCityFilter)

	for _, tc := range []struct {
		corpo  string
		status int
		texto  string
	}{
		{`{"name":"SÃO PAULO","uf":"SP"}`, http.StatusCreated, `"name":"São Paulo","ibge_code":""`},
		{`{"name":"sao paulo","uf":"SP"}`, http.StatusOK, `"name":"São Paulo"`},
		{`{"name":"Santos"}`, http.StatusBadRequest, `"fieldErrors":{"uf":`},
		{`{"name":"Santos","uf":"ZZ"}`, http.StatusBadRequest, `"fieldErrors":{"uf":`},
		{`{"name":"A","uf":"SP"}`, http.StatusBadRequest, `"fieldErrors":{"name":`},
		{`{"name":"` + strings.Repeat("a", 101) + `","uf":"SP"}`, http.StatusBadRequest, `"fieldErrors":{"name":`},
		{`{"name":"Santos","uf":"SP","ibge_code":"123"}`, http.StatusBadRequest, `"fieldErrors":{"ibge_code":`},
	} {
		rec := chamar(router, http.MethodPost, "/cities", tc.corpo)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.texto) {
			t.Errorf("%s: %d %s, quer %d com %s", tc.corpo, rec.Code, rec.Body, tc.status, tc.texto)
		}
	}
	rec := chamar(router, http.MethodPost, "/cities/filter", `{"search":"sao","uf":"SP"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":{"data":[{"id":1,`) || !strings.Contains(rec.Body.String(), `"totalRows":1`) {
		t.Errorf("filtro: %d %s", rec.Code, rec.Body)
	}
}

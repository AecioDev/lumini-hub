package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lumini-hub/api.core/internal/repository"
	"lumini-hub/common/config"

	"github.com/gin-gonic/gin"
)

// As rotas que não pedem permissão ainda exigem login.
func TestRotasSemPermissao_ExigemLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRoutes(router.Group("/api"), repository.NewUnitOfWork(nil), &config.Config{})

	for _, r := range [][2]string{
		{http.MethodPost, "/api/cities"},
		{http.MethodPost, "/api/cities/filter"},
		{http.MethodGet, "/api/cep/79002000"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(r[0], r[1], strings.NewReader("{}")))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem login = %d, quer 401", r[0], r[1], rec.Code)
		}
	}
}

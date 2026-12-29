package middlewares

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuditoria_CadastroGuardaONumeroDoRegistro(t *testing.T) {
	grande := strings.Repeat("x", auditMaxDetails+1)
	casos := []struct {
		nome, rota, path string
		data             any
		quer             string
	}{
		{"cadastro", "/api/customers", "/api/customers", map[string]any{"id": 12}, "12"},
		{"número grande sem notação científica", "/api/customers", "/api/customers", map[string]any{"id": 12345678}, "12345678"},
		{"conteúdo grande", "/api/customers", "/api/customers", map[string]any{"id": 7, "notes": grande}, "7"},
		{"com :id vale o da rota", "/api/users/:id/invite", "/api/users/3/invite", map[string]any{"id": 99}, "3"},
		{"outro parâmetro não é cadastro", "/api/x/:companyId/test", "/api/x/3/test", map[string]any{"id": 99}, ""},
		{"sem id na resposta", "/api/customers", "/api/customers", map[string]any{"name": "a"}, ""},
		{"sem data", "/api/customers", "/api/customers", nil, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := auditar(t, http.MethodPost, c.path, func(r *gin.Engine) { r.POST(c.rota, responder(201, c.data)) })
			if len(got) != 1 {
				t.Fatalf("registros = %d, quer 1", len(got))
			}
			if got[0].EntityID != c.quer {
				t.Errorf("entity_id = %q, quer %q", got[0].EntityID, c.quer)
			}
		})
	}
}

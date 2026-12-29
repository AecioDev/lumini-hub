package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// SetupRoutes também prova que /users/names não conflita com /users/:id.
func TestNomesDeUsuarios_SemSessaoEh401(t *testing.T) {
	router, _ := notificationRouter(nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/users/names?ids=1", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão: %d", w.Code)
	}
}

package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"lumini-hub/common/config"
	"lumini-hub/common/middlewares"

	"github.com/gin-gonic/gin"
)

func authAuditRouter(events *[]middlewares.AuthEvent) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := &AuthHandler{cfg: &config.Config{}, audit: func(_ *gin.Context, e middlewares.AuthEvent, _ time.Duration) {
		*events = append(*events, e)
	}}
	router := gin.New()
	router.POST("/api/auth/login", h.Login)
	router.POST("/api/auth/logout", func(c *gin.Context) {
		c.Set("userID", uint(7))
		c.Set("username", "ana")
	}, h.Logout)
	return router
}

func TestLogout_Audita(t *testing.T) {
	var events []middlewares.AuthEvent
	w := httptest.NewRecorder()
	authAuditRouter(&events).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))

	want := middlewares.AuthEvent{Kind: middlewares.AuthEventLogout, UserID: 7, Username: "ana"}
	if w.Code != http.StatusOK || len(events) != 1 || events[0] != want {
		t.Errorf("status %d, eventos %+v", w.Code, events)
	}
}

func TestLogin_PedidoInvalidoNaoAudita(t *testing.T) {
	var events []middlewares.AuthEvent
	w := httptest.NewRecorder()
	authAuditRouter(&events).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"ana"}`)))

	if w.Code != http.StatusBadRequest || len(events) != 0 {
		t.Errorf("status %d, eventos %+v", w.Code, events)
	}
}

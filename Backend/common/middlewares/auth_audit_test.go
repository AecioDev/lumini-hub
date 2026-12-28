package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lumini-hub/common/database"

	"github.com/gin-gonic/gin"
)

// Contrato dos registros de sessão (CFG-072).
func TestBuildAuthEntry(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		event  AuthEvent
		path   string
		status int
		action string
	}{
		{AuthEvent{Kind: AuthEventLogin, UserID: 7, Username: "ana"}, "/api/auth/login", 200, "LOGIN /api/auth/login"},
		{AuthEvent{Kind: AuthEventLoginFailed, UserID: 7, Username: "ana", Reason: "invalid_password"}, "/api/auth/login", 401, "LOGIN_FAILED /api/auth/login"},
		{AuthEvent{Kind: AuthEventLoginFailed, Reason: "unknown_user"}, "/api/auth/login", 401, "LOGIN_FAILED /api/auth/login"},
		{AuthEvent{Kind: AuthEventLogout, UserID: 7, Username: "ana"}, "/api/auth/logout", 200, "LOGOUT /api/auth/logout"},
	}

	for _, tc := range cases {
		var entry database.SystemLog
		router := gin.New()
		router.POST(tc.path, func(c *gin.Context) {
			c.Status(tc.status)
			entry = buildAuthEntry(c, tc.event, time.Millisecond)
		})
		req := httptest.NewRequest(http.MethodPost, tc.path+"?q=segredo", nil)
		req.RemoteAddr = "203.0.113.9:1234"
		req.Header.Set("User-Agent", "teste")
		router.ServeHTTP(httptest.NewRecorder(), req)

		if entry.Action != tc.action || entry.EntityType != "auth" || entry.EntityID != "" || entry.IPAddress != "203.0.113.9" {
			t.Errorf("%s: registro fora do contrato: %+v", tc.action, entry)
		}
		if entry.Details["status"] != tc.status || entry.Details["user_agent"] != "teste" {
			t.Errorf("%s: details: %v", tc.action, entry.Details)
		}
		if tc.event.UserID == 0 {
			if entry.UserID != nil {
				t.Errorf("%s: sem conta não há user_id", tc.action)
			}
		} else if entry.UserID == nil || *entry.UserID != tc.event.UserID {
			t.Errorf("%s: user_id = %v", tc.action, entry.UserID)
		}
		for key, want := range map[string]string{"username": tc.event.Username, "reason": tc.event.Reason} {
			got, ok := entry.Details[key]
			if ok != (want != "") || (ok && got != want) {
				t.Errorf("%s: %s = %v, esperava %q", tc.action, key, got, want)
			}
		}
	}
}

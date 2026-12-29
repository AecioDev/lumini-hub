package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lumini-hub/common/config"
	"lumini-hub/common/middlewares"

	"github.com/gin-gonic/gin"
)

// Os cookies seguem o COOKIE_SECURE, e não o APP_ENV. O logout é o caminho do auth.go que
// escreve cookies sem precisar de banco.
func TestLogout_CookieSecure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		env    string
		secure bool
	}{{"staging", true}, {"production", false}}

	for _, tc := range cases {
		h := &AuthHandler{
			cfg: &config.Config{
				App:      config.AppConfig{Env: tc.env},
				Security: config.SecurityConfig{CookieSecure: tc.secure},
			},
			audit: func(*gin.Context, middlewares.AuthEvent, time.Duration) {},
		}
		router := gin.New()
		router.POST("/logout", h.Logout)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/logout", nil))

		cookies := w.Result().Cookies()
		if len(cookies) != 2 {
			t.Fatalf("APP_ENV=%s: %d cookies, esperados 2", tc.env, len(cookies))
		}
		for _, c := range cookies {
			if c.Secure != tc.secure || !c.HttpOnly {
				t.Errorf("APP_ENV=%s, %s: Secure=%v HttpOnly=%v", tc.env, c.Name, c.Secure, c.HttpOnly)
			}
		}
	}
}

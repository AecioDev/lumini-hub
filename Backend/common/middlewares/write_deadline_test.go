package middlewares

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"

	"lumini-hub/common/database"
	"lumini-hub/common/httpdeadline"

	"github.com/gin-gonic/gin"
)

// Prazo por rota (CFG-077), com servidor HTTP de verdade: o serviço com o gin e o middleware da auditoria (que troca
// o ResponseWriter) e, na frente, um proxy como o api.gateway. O prazo geral é curto e a rota demora mais que ele.
func TestPrazoPorRota(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const geral, demora = 200 * time.Millisecond, 500 * time.Millisecond

	serve := func(h http.Handler) *httptest.Server {
		s := httptest.NewUnstartedServer(h)
		s.Config.WriteTimeout = geral
		s.Start()
		t.Cleanup(s.Close)
		return s
	}

	service := gin.New()
	service.Use(auditMiddleware(service, func(database.SystemLog) {}))
	slow := func(c *gin.Context) {
		if _, wrapped := c.Writer.(*bodyCapture); !wrapped {
			t.Error("o teste precisa passar pelo ResponseWriter da auditoria")
		}
		time.Sleep(demora)
		c.String(http.StatusOK, "ok")
	}
	service.POST("/api/system-settings/email/test", httpdeadline.Middleware(5*time.Second, geral), slow)
	service.POST("/api/outra", slow)
	backend := serve(service)

	target, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(target)
	gateway := gin.New()
	gateway.NoRoute(func(c *gin.Context) {
		if httpdeadline.IsMailTest(c.Request.Method, c.Request.URL.Path) {
			httpdeadline.Extend(c.Writer, 6*time.Second, geral)
		}
		proxy.ServeHTTP(c.Writer, c.Request)
	})
	front := serve(gateway)

	call := func(base, path string) bool {
		resp, err := http.Post(base+path, "application/json", strings.NewReader("{}"))
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		return err == nil && resp.StatusCode == http.StatusOK && string(body) == "ok"
	}

	for nome, base := range map[string]string{"direto": backend.URL, "pelo proxy": front.URL} {
		if !call(base, "/api/system-settings/email/test") {
			t.Errorf("%s: a rota com prazo próprio foi cortada", nome)
		}
		// Depois dela (mesma conexão reaproveitada), as demais seguem com o prazo geral.
		if call(base, "/api/outra") {
			t.Errorf("%s: a rota comum deveria continuar com o prazo geral", nome)
		}
	}
}

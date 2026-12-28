// Package httpdeadline dá a algumas rotas um prazo de resposta maior que o geral do servidor (SERVER_WRITE_TIMEOUT).
// Hoje, as que esperam um envio de e-mail (CFG-077). Fica fora de common/middlewares para o api.gateway usá-lo sem
// levar o banco junto.
package httpdeadline

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	// MailRoute é o prazo, no serviço, das rotas que esperam um envio (o SMTP inteiro dura no máximo 20 s).
	MailRoute = 25 * time.Second
	// MailGateway é o prazo das mesmas rotas no api.gateway: um pouco maior, para a resposta do serviço chegar.
	MailGateway = 28 * time.Second
)

// Extend troca o prazo de resposta só desta requisição para d, a contar de agora. Não faz nada quando o prazo geral
// do servidor (serverTimeout) já é maior ou está desligado (zero): nunca encurta o que o servidor permite, e sem
// prazo geral o net/http não repõe o da conexão no pedido seguinte.
func Extend(w http.ResponseWriter, d, serverTimeout time.Duration) {
	if serverTimeout <= 0 || serverTimeout >= d {
		return
	}
	// O ResponseController chega à conexão pelo Unwrap de cada ResponseWriter do caminho.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(d)); err != nil {
		log.Printf("[prazo] não foi possível aumentar o prazo de resposta: %v", err)
	}
}

// Middleware aplica Extend à rota.
func Middleware(d, serverTimeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		Extend(c.Writer, d, serverTimeout)
		c.Next()
	}
}

// IsMailTest diz se o pedido é um dos e-mails de teste, as rotas públicas que esperam o envio (o api.gateway não
// repassa as internas).
func IsMailTest(method, path string) bool {
	if method != http.MethodPost {
		return false
	}
	return path == "/api/system-settings/email/test" ||
		(strings.HasPrefix(path, "/api/company-email-configs/by-company/") && strings.HasSuffix(path, "/test"))
}

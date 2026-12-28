package middlewares

import (
	"time"

	"lumini-hub/common/database"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Eventos de sessão que entram em system_logs. O resto de /api/auth/* não é auditado.
const (
	AuthEventLogin       = "LOGIN"
	AuthEventLoginFailed = "LOGIN_FAILED"
	AuthEventLogout      = "LOGOUT"
)

// authEntityType é o entity_type dos três eventos.
const authEntityType = "auth"

// AuthEvent descreve uma entrada, falha de entrada ou saída. UserID e Username são os da conta
// (zero e vazio quando ela não existe): nada do que foi digitado entra aqui.
type AuthEvent struct {
	Kind     string
	UserID   uint
	Username string
	Reason   string // só em LOGIN_FAILED
}

// AuthAuditor registra um evento de sessão. Deve ser chamado depois da resposta montada, para o
// status gravado ser o dela.
type AuthAuditor func(c *gin.Context, event AuthEvent, latency time.Duration)

// NewAuthAuditor grava os eventos em system_logs, em segundo plano como o LoggerMiddleware: uma
// falha de gravação só aparece no log do servidor e não impede entrar nem sair. O registro leva o nome da conta:
// a gravação vai para o log sem os valores (CFG-086).
func NewAuthAuditor(db *gorm.DB) AuthAuditor {
	return func(c *gin.Context, event AuthEvent, latency time.Duration) {
		saveInBackground(database.HideQueryValues(db), buildAuthEntry(c, event, latency))
	}
}

func buildAuthEntry(c *gin.Context, event AuthEvent, latency time.Duration) database.SystemLog {
	entry := newAuditEntry(c, event.Kind+" "+c.FullPath(), authEntityType, latency)
	if event.UserID != 0 {
		entry.UserID = &event.UserID
	}
	if event.Username != "" {
		entry.Details["username"] = event.Username
	}
	if event.Reason != "" {
		entry.Details["reason"] = event.Reason
	}
	return *entry
}

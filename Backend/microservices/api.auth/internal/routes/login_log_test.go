package routes

import (
	"bytes"
	"log"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"lumini-hub/api.auth/internal/domain"

	"gorm.io/gorm/logger"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// CFG-086, com o log do banco no nível de development (precisa de Postgres).
func TestLogin_NaoLevaDadosDaContaAoLogESoGravaLastLogin(t *testing.T) {
	db, router := sessionAuditSetup(t)
	var antes domain.User
	db.Where("username = ?", "ana").First(&antes)

	// db.Logger está no Config compartilhado com as rotas: trocar aqui vale para elas.
	out := &syncBuffer{}
	original := db.Logger
	db.Logger = logger.New(log.New(out, "", 0), logger.Config{LogLevel: logger.Info})
	w := post(router, "/api/auth/login", `{"username":"ana","password":"senha-correta"}`)
	for i := 0; i < 100 && !strings.Contains(out.String(), "system_logs"); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(100 * time.Millisecond)
	db.Logger = original
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body)
	}

	text := out.String()
	if !strings.Contains(text, "last_login") || !strings.Contains(text, "system_logs") {
		t.Fatalf("o log deveria ter a gravação do acesso e a auditoria:\n%s", text)
	}
	for _, proibido := range []string{"'ana'", `"ana"`, "exemplo.com", "$2a$"} {
		if strings.Contains(text, proibido) {
			t.Errorf("o log do login traz %q:\n%s", proibido, text)
		}
	}

	var depois domain.User
	db.First(&depois, antes.ID)
	if depois.LastLogin == nil || !depois.UpdatedAt.Equal(antes.UpdatedAt) {
		t.Errorf("last_login gravado sem mudar updated_at: %+v (antes %v)", depois, antes.UpdatedAt)
	}
}

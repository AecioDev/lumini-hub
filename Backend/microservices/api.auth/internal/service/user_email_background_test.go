package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/internalmail"
)

// Envio em segundo plano (CFG-077), sem banco.

type mailerQueEntraEmPanico struct{ internalmail.Sender }

func (mailerQueEntraEmPanico) SendUserWelcome(context.Context, internalmail.UserWelcomeRequest) error {
	panic("segredo-no-panic")
}

type mailerPreso struct {
	internalmail.Sender
	libera chan struct{}
}

func (m mailerPreso) SendUserWelcome(context.Context, internalmail.UserWelcomeRequest) error {
	<-m.libera
	return nil
}

func TestEnvio_NaoFazQuemChamouEsperar(t *testing.T) {
	mailer := mailerPreso{libera: make(chan struct{})}
	defer close(mailer.libera)
	voltou := make(chan struct{})
	go func() {
		NewPasswordResetService(nil, mailer).SendWelcome(domain.User{}, "x", false, func(error) {})
		close(voltou)
	}()
	select {
	case <-voltou:
	case <-time.After(2 * time.Second):
		t.Fatal("o cadastro ficou esperando o e-mail")
	}
}

func TestEnvio_PanicViraFalhaENaoDerruba(t *testing.T) {
	falha := make(chan error, 1)
	NewPasswordResetService(nil, mailerQueEntraEmPanico{}).SendWelcome(domain.User{}, "x", false, func(err error) { falha <- err })
	select {
	case err := <-falha:
		if strings.Contains(err.Error(), "segredo") {
			t.Errorf("o motivo não leva o valor do panic: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("o aviso de falha não chegou")
	}

	// Panic no próprio aviso: o dispatch segura, o processo segue.
	feito := make(chan struct{})
	runInBackground(func() { defer close(feito); panic("no aviso") })
	<-feito
	time.Sleep(50 * time.Millisecond)
}

// P1.1: a limpeza do motivo não corta o endereço do servidor de e-mail, nem com nome longo.
func TestMotivoDoEmail_MantemOServidor(t *testing.T) {
	for _, reason := range []string{
		"não foi possível conectar ao servidor de e-mail smtp.exemplo.com:587",
		"não foi possível conectar ao servidor de e-mail 127.0.0.1:1025",
		"o servidor de e-mail email-transacional-da-empresa-de-materiais.com.br:465 não respondeu a tempo",
		"autenticação recusada pelo servidor: 535 senha incorreta",
	} {
		if got := safeEmailFailureReason(reason, ""); got != reason {
			t.Errorf("%q virou %q", reason, got)
		}
	}
}

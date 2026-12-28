package service

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"lumini-hub/api.auth/internal/domain"
)

// Notifier avisa um usuário dentro do sistema (implementado por NotificationService).
type Notifier interface {
	Notify(domain.NewNotification) error
}

// emailFailureReasonMax deixa a orientação do fim da mensagem caber junto com o nome do usuário.
const emailFailureReasonMax = 250

var (
	noticeURLPattern   = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
	// O endereço do servidor de e-mail (nome:porta) é casado antes, para um nome longo não passar por token.
	noticeTokenPattern = regexp.MustCompile(`(?:[A-Za-z0-9\-]+\.)+[A-Za-z]{2,}:\d+|[A-Za-z0-9_\-]{32,}`)
)

// safeEmailFailureReason deixa o motivo do e-mail pronto para a notificação: sem endereço (o link do convite), sem nada com cara de token e sem a senha provisória. password pode ser vazia.
func safeEmailFailureReason(reason, password string) string {
	if password != "" {
		reason = strings.ReplaceAll(reason, password, "***")
	}
	reason = noticeURLPattern.ReplaceAllString(reason, "(endereço omitido)")
	reason = noticeTokenPattern.ReplaceAllStringFunc(reason, func(found string) string {
		if strings.Contains(found, ":") {
			return found
		}
		return "***"
	})
	// O motivo vem depois de dois-pontos: "O e-mail do sistema..." entra com minúscula.
	if strings.HasPrefix(reason, "O ") {
		reason = "o " + reason[2:]
	}
	return strings.TrimRight(cutText(reason, emailFailureReasonMax), ". ")
}

// emailFailureHandler é o que fazer quando o envio em segundo plano falha: avisar quem pediu. password é a senha
// provisória (vazia no convite), para ser apagada do motivo.
func (s *UserService) emailFailureHandler(requesterID uint, user domain.User, password string) func(error) {
	return func(err error) {
		s.notifyEmailFailure(requesterID, user, safeEmailFailureReason(err.Error(), password))
	}
}

// notifyEmailFailure avisa quem fez o pedido de que o e-mail do usuário cadastrado não saiu. A falha do aviso só
// vai para o log: nunca desfaz nem atrapalha o cadastro ou o reenvio.
func (s *UserService) notifyEmailFailure(requesterID uint, user domain.User, reason string) {
	err := s.notifier.Notify(domain.NewNotification{
		UserID: requesterID,
		Type:   domain.NotificationTypeUserEmailFailed,
		Level:  domain.NotificationLevelWarning,
		Title:  "E-mail não enviado",
		Message: fmt.Sprintf(`O e-mail para %s não foi enviado: %s. Use "Reenviar convite" na tela de Usuários.`,
			user.Name, reason),
		Link: "/settings/users",
	})
	if err != nil {
		log.Printf("Notificação: não foi possível avisar o usuário %d sobre o e-mail do usuário %d: %v", requesterID, user.ID, err)
	}
}

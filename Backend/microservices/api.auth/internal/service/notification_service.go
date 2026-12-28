package service

import (
	"errors"
	"strings"
	"time"
	"unicode"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/common/utils"
)

// ErrInvalidNotification: o aviso pedido não tem destinatário, assunto ou título, ou o nível ou o link não valem.
var ErrInvalidNotification = errors.New("notificação inválida")

// NotificationService é o único caminho para criar e ler notificações: quem quiser avisar alguém usa o Notify.
type NotificationService struct {
	repo repository.NotificationRepository
}

// NewNotificationService cria o serviço de notificações.
func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// Notify cria o aviso para um usuário. Os textos são cortados no tamanho da coluna; o nível precisa ser um dos
// quatro e o link, vazio ou um caminho interno. Nunca ponha senha, token nem link com token na mensagem.
func (s *NotificationService) Notify(n domain.NewNotification) error {
	notification := domain.Notification{
		UserID:  n.UserID,
		Type:    cutText(n.Type, domain.NotificationTypeMax),
		Level:   n.Level,
		Title:   cutText(n.Title, domain.NotificationTitleMax),
		Message: cutText(n.Message, domain.NotificationMessageMax),
		Link:    n.Link,
	}
	if notification.UserID == 0 || notification.Type == "" || notification.Title == "" ||
		!validNotificationLevel(n.Level) || !validNotificationLink(n.Link) {
		return ErrInvalidNotification
	}
	return s.repo.Create(&notification)
}

// List devolve as notificações do usuário, da mais nova para a mais antiga.
func (s *NotificationService) List(userID uint, pagination utils.Pagination) (*domain.ApiNotificationListPaginated, error) {
	pagination.Sort, pagination.Order = "id", "desc" // a ordem é fixa: o que vier na URL é ignorado
	notifications, err := s.repo.FindByUser(userID, &pagination)
	if err != nil {
		return nil, err
	}
	items := make([]domain.ApiNotification, 0, len(notifications))
	for _, notification := range notifications {
		items = append(items, notification.ToDTO())
	}
	return &domain.ApiNotificationListPaginated{Notifications: items, Pagination: *utils.ApiPaginationFromModel(&pagination)}, nil
}

// CountUnread conta as não lidas do usuário.
func (s *NotificationService) CountUnread(userID uint) (int64, error) {
	return s.repo.CountUnread(userID)
}

// MarkRead marca uma notificação do usuário como lida. De outro usuário ou inexistente: utils.ErrNotFound.
func (s *NotificationService) MarkRead(userID, id uint) error {
	exists, err := s.repo.Exists(userID, id)
	if err != nil {
		return err
	}
	if !exists {
		return utils.ErrNotFound
	}
	return s.repo.MarkRead(userID, id, time.Now())
}

// MarkAllRead marca como lidas todas as do usuário.
func (s *NotificationService) MarkAllRead(userID uint) error {
	return s.repo.MarkAllRead(userID, time.Now())
}

// cutText limpa o que o Postgres recusaria (UTF-8 inválido e byte zero) e corta em caracteres.
func cutText(text string, max int) string {
	text = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(text, ""), "\x00", ""))
	if runes := []rune(text); len(runes) > max {
		return string(runes[:max])
	}
	return text
}

func validNotificationLevel(level string) bool {
	switch level {
	case domain.NotificationLevelInfo, domain.NotificationLevelSuccess, domain.NotificationLevelWarning, domain.NotificationLevelError:
		return true
	}
	return false
}

// validNotificationLink aceita vazio ou um caminho do próprio sistema. "//host" e "/\host" o navegador lê como
// outro endereço, e caracteres de controle são ignorados por ele (o que viraria "//").
func validNotificationLink(link string) bool {
	if link == "" {
		return true
	}
	return strings.HasPrefix(link, "/") && !strings.HasPrefix(link, "//") &&
		!strings.Contains(link, `\`) && strings.IndexFunc(link, unicode.IsControl) < 0 &&
		len([]rune(link)) <= domain.NotificationLinkMax
}

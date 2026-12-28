package domain

import (
	"time"

	"lumini-hub/common/utils"
)

// Níveis de uma notificação (coluna level).
const (
	NotificationLevelInfo    = "info"
	NotificationLevelSuccess = "success"
	NotificationLevelWarning = "warning"
	NotificationLevelError   = "error"
)

// NotificationTypeUserEmailFailed: o e-mail de um usuário cadastrado (convite ou dados de acesso) não saiu.
const NotificationTypeUserEmailFailed = "user_email_failed"

// Tamanhos das colunas de notifications: o NotificationService corta ou recusa o que passa disso antes do banco.
const (
	NotificationTypeMax    = 50
	NotificationTitleMax   = 150
	NotificationMessageMax = 500
	NotificationLinkMax    = 255
)

// Notification é um aviso para um usuário específico (o sininho). Só o NotificationService grava nesta tabela.
type Notification struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"not null"`
	UserID    uint      `gorm:"not null;index:idx_notifications_user_read,priority:1"` // destinatário
	Type      string    `gorm:"size:50;not null"`
	Level     string    `gorm:"size:10;not null"`
	Title     string    `gorm:"size:150;not null"`
	Message   string    `gorm:"size:500"`
	Link      string    `gorm:"size:255"` // caminho interno começando com uma única "/"; vazio se não houver
	// ReadAt vazio = não lida.
	ReadAt *time.Time `gorm:"index:idx_notifications_user_read,priority:2"`
}

// NewNotification é o pedido de aviso feito ao NotificationService.Notify.
type NewNotification struct {
	UserID  uint
	Type    string
	Level   string
	Title   string
	Message string
	Link    string
}

// ApiNotification é a notificação como a API devolve.
type ApiNotification struct {
	ID        uint       `json:"id"`
	CreatedAt time.Time  `json:"created_at"`
	Type      string     `json:"type"`
	Level     string     `json:"level"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Link      string     `json:"link"`
	ReadAt    *time.Time `json:"read_at"`
}

// ToDTO converte para o formato da API (o destinatário é sempre quem pediu, por isso não vai).
func (n Notification) ToDTO() ApiNotification {
	return ApiNotification{
		ID:        n.ID,
		CreatedAt: n.CreatedAt,
		Type:      n.Type,
		Level:     n.Level,
		Title:     n.Title,
		Message:   n.Message,
		Link:      n.Link,
		ReadAt:    n.ReadAt,
	}
}

// ApiNotificationListPaginated é a resposta de GET /notifications.
type ApiNotificationListPaginated struct {
	Notifications []ApiNotification   `json:"data"`
	Pagination    utils.ApiPagination `json:"pagination"`
}

// ApiUnreadCount é a resposta de GET /notifications/unread-count.
type ApiUnreadCount struct {
	Count int64 `json:"count"`
}

package repository

import (
	"time"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/common/utils"

	"gorm.io/gorm"
)

// NotificationRepository acessa a tabela notifications. Toda leitura e marcação filtra pelo destinatário.
type NotificationRepository interface {
	Create(notification *domain.Notification) error
	FindByUser(userID uint, pagination *utils.Pagination) ([]domain.Notification, error)
	CountUnread(userID uint) (int64, error)
	Exists(userID, id uint) (bool, error)
	MarkRead(userID, id uint, at time.Time) error
	MarkAllRead(userID uint, at time.Time) error
}

type notificationRepository struct {
	db *gorm.DB
}

// NewNotificationRepository cria o repositório de notificações.
func NewNotificationRepository(db *gorm.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(notification *domain.Notification) error {
	return r.db.Create(notification).Error
}

func (r *notificationRepository) FindByUser(userID uint, pagination *utils.Pagination) ([]domain.Notification, error) {
	query := r.db.Model(&domain.Notification{}).Where("user_id = ?", userID)
	query, err := utils.Paginate(&domain.Notification{}, pagination, query)
	if err != nil {
		return nil, err
	}
	var notifications []domain.Notification
	if err := query.Find(&notifications).Error; err != nil {
		return nil, err
	}
	return notifications, nil
}

func (r *notificationRepository) CountUnread(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&count).Error
	return count, err
}

func (r *notificationRepository) Exists(userID, id uint) (bool, error) {
	var count int64
	err := r.db.Model(&domain.Notification{}).Where("id = ? AND user_id = ?", id, userID).Count(&count).Error
	return count > 0, err
}

// MarkRead só preenche a data de quem ainda não foi lida: marcar de novo não a muda.
func (r *notificationRepository) MarkRead(userID, id uint, at time.Time) error {
	return r.db.Model(&domain.Notification{}).
		Where("id = ? AND user_id = ? AND read_at IS NULL", id, userID).
		Update("read_at", at).Error
}

func (r *notificationRepository) MarkAllRead(userID uint, at time.Time) error {
	return r.db.Model(&domain.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", at).Error
}

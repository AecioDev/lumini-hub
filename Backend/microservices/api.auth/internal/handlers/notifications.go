package handlers

import (
	"errors"
	"net/http"

	"lumini-hub/api.auth/internal/domain"
	"lumini-hub/api.auth/internal/repository"
	"lumini-hub/api.auth/internal/service"
	"lumini-hub/common/utils"
	"lumini-hub/common/utils/path"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NotificationHandler atende as notificações do usuário logado. O destinatário vem sempre da sessão.
type NotificationHandler struct {
	notificationService *service.NotificationService
}

// NewNotificationHandler cria o handler de notificações.
func NewNotificationHandler(db *gorm.DB) *NotificationHandler {
	return &NotificationHandler{
		notificationService: service.NewNotificationService(repository.NewNotificationRepository(db)),
	}
}

// GetNotifications lista as notificações do usuário logado
//
//	@Summary		Lista as notificações
//	@Description	Notificações do usuário logado, da mais nova para a mais antiga (no máximo 100 por página).
//	@Tags			Notificações
//	@Produce		json
//	@Param			page	query		int	false	"Página"
//	@Param			limit	query		int	false	"Itens por página"
//	@Success		200		{object}	utils.Response{data=domain.ApiNotificationListPaginated}
//	@Failure		401		{object}	utils.Response
//	@Router			/notifications [get]
//	@Security		ApiKeyAuth
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	list, err := h.notificationService.List(c.GetUint("userID"), utils.GetPaginationParams(c))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao buscar as notificações", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Notificações encontradas", list, nil)
}

// GetUnreadCount conta as notificações não lidas do usuário logado
//
//	@Summary		Conta as notificações não lidas
//	@Tags			Notificações
//	@Produce		json
//	@Success		200	{object}	utils.Response{data=domain.ApiUnreadCount}
//	@Failure		401	{object}	utils.Response
//	@Router			/notifications/unread-count [get]
//	@Security		ApiKeyAuth
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	count, err := h.notificationService.CountUnread(c.GetUint("userID"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao contar as notificações", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Notificações não lidas", domain.ApiUnreadCount{Count: count}, nil)
}

// MarkNotificationRead marca uma notificação do usuário logado como lida
//
//	@Summary		Marca a notificação como lida
//	@Description	Marcar de novo não muda a data. De outro usuário ou inexistente: 404.
//	@Tags			Notificações
//	@Produce		json
//	@Param			id	path		int	true	"ID da notificação"
//	@Success		200	{object}	utils.Response
//	@Failure		401	{object}	utils.Response
//	@Failure		404	{object}	utils.Response
//	@Router			/notifications/{id}/read [put]
//	@Security		ApiKeyAuth
func (h *NotificationHandler) MarkNotificationRead(c *gin.Context) {
	id, err := path.IdFromPathParamOrSendError(c)
	if err != nil {
		return
	}
	err = h.notificationService.MarkRead(c.GetUint("userID"), id)
	switch {
	case err == nil:
		utils.SuccessResponse(c, http.StatusOK, "Notificação marcada como lida", nil, nil)
	case errors.Is(err, utils.ErrNotFound):
		utils.ErrorResponse(c, http.StatusNotFound, "Notificação não encontrada", err.Error())
	default:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao marcar a notificação", err.Error())
	}
}

// MarkAllNotificationsRead marca como lidas todas as notificações do usuário logado
//
//	@Summary		Marca todas como lidas
//	@Tags			Notificações
//	@Produce		json
//	@Success		200	{object}	utils.Response
//	@Failure		401	{object}	utils.Response
//	@Router			/notifications/read-all [put]
//	@Security		ApiKeyAuth
func (h *NotificationHandler) MarkAllNotificationsRead(c *gin.Context) {
	if err := h.notificationService.MarkAllRead(c.GetUint("userID")); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Erro ao marcar as notificações", err.Error())
		return
	}
	utils.SuccessResponse(c, http.StatusOK, "Notificações marcadas como lidas", nil, nil)
}

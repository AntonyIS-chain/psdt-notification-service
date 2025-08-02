package services

import (
	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/ports"
)

type NotificationHandler struct {
	notifier ports.Notifier
}

func NewNotificationHandler(n ports.Notifier) *NotificationHandler {
	return &NotificationHandler{notifier: n}
}

func (h *NotificationHandler) Handle(notification domain.Notification) error {
	return h.notifier.Send(notification)
}

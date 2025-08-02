package ports

import "github.com/AntonyIS-chain/psdt-notification-service/internal/core/domain"

type Notifier interface {
	Send(notification domain.Notification) error
}

type NotificationHandler interface {
	Handle(notification domain.Notification) error
}

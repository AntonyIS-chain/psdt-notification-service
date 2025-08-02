package notifier

import (
	"fmt"

	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/domain"
)

type EmailNotifier struct {
	smtpHost string
}

func NewEmailNotifier(host string) *EmailNotifier {
	return &EmailNotifier{smtpHost: host}
}

func (e *EmailNotifier) Send(n domain.Notification) error {
	// Fake send for now
	fmt.Printf("[Email] To: %s | Template: %s | Data: %v\n", n.Recipient, n.Template, n.Data)
	return nil
}

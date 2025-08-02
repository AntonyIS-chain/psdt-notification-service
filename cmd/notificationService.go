package cmd

import (
	"log"

	"github.com/AntonyIS-chain/psdt-notification-service/internal/adapters/kafka"
	"github.com/AntonyIS-chain/psdt-notification-service/internal/adapters/notifier"
	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/services"
)

func RunService() {
	// Set up your notifier (e.g., email or SMS notifier)
	emailNotifier := notifier.NewEmailNotifier("smtp.example.com")
	notificationHandler := services.NewNotificationHandler(emailNotifier)

	// List of topics the service should subscribe to
	topics := []string{
		// "user.created",
		// "user.updated",
		// "user.deleted",
		// "ticket.created",
		// "ticket.comment.added",
		// "ticket.closed",
		// "api.registered",
		"api.events",
		// "api.updated",
		// "sandbox.access.requested",
		// "sandbox.access.granted",
	}

	// Kafka broker(s)
	brokers := []string{"localhost:9092"}
	groupID := "notification-group"

	// Start a consumer for each topic
	for _, topic := range topics {
		topic := topic // capture variable for goroutine
		go func() {
			consumer := kafka.NewConsumer(brokers, topic, groupID, notificationHandler)
			log.Printf("Started consumer for topic: %s\n", topic)
			if err := consumer.Consume(); err != nil {
				log.Printf("Error consuming topic %s: %v\n", topic, err)
			}
		}()
	}

	// Block forever
	select {}
}

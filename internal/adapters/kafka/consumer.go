package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/domain"
	"github.com/AntonyIS-chain/psdt-notification-service/internal/core/ports"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader  *kafka.Reader
	handler ports.NotificationHandler
}

func NewConsumer(brokers []string, topic, groupID string, handler ports.NotificationHandler) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})

	return &Consumer{
		reader:  reader,
		handler: handler,
	}
}

func (c *Consumer) Consume() error {
	fmt.Println("Kafka consumer started for topic:", c.reader.Config().Topic)
	for {
		msg, err := c.reader.ReadMessage(context.Background())
		if err != nil {
			return err
		}

		var notif domain.Notification
		if err := json.Unmarshal(msg.Value, &notif); err != nil {
			fmt.Println("Failed to decode notification:", err)
			continue
		}

		if err := c.handler.Handle(notif); err != nil {
			fmt.Println("Failed to send notification:", err)
		}
	}
}

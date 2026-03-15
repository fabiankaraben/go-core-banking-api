package messaging

import (
	"context"
	"encoding/json"
	"log"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	amqp "github.com/rabbitmq/amqp091-go"
)

// ConsumerFunc is a handler called when a message is successfully decoded.
type ConsumerFunc func(ctx context.Context, msg domain.TransactionCompletedMessage) error

// StartConsumer launches a goroutine that reads from queueName and calls handler.
// On processing failure it nacks the message (triggers DLQ routing after max retries).
func StartConsumer(ctx context.Context, ch *amqp.Channel, queueName string, handler ConsumerFunc) error {
	deliveries, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case d, ok := <-deliveries:
				if !ok {
					return
				}
				var msg domain.TransactionCompletedMessage
				if err := json.Unmarshal(d.Body, &msg); err != nil {
					log.Printf("[consumer:%s] unmarshal error: %v — nacking", queueName, err)
					_ = d.Nack(false, false)
					continue
				}
				if err := handler(ctx, msg); err != nil {
					log.Printf("[consumer:%s] handler error: %v — nacking", queueName, err)
					_ = d.Nack(false, false)
					continue
				}
				_ = d.Ack(false)
			}
		}
	}()

	return nil
}

// NotificationHandler is a stub handler simulating sending a notification.
func NotificationHandler(_ context.Context, msg domain.TransactionCompletedMessage) error {
	log.Printf("[notification] transfer %s: %s -> %s amount=%s %s",
		msg.TransactionID, msg.SourceID, msg.DestinationID, msg.Amount.String(), msg.Currency)
	return nil
}

// FraudCheckHandler is a stub handler simulating a fraud analysis check.
func FraudCheckHandler(_ context.Context, msg domain.TransactionCompletedMessage) error {
	log.Printf("[fraud-check] analysing transfer %s amount=%s %s",
		msg.TransactionID, msg.Amount.String(), msg.Currency)
	return nil
}

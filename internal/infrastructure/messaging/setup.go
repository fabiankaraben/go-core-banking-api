package messaging

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeName        = "banking.events"
	ExchangeType        = "topic"
	NotificationQueue   = "notification.queue"
	FraudCheckQueue     = "fraud-check.queue"
	NotificationDLQ     = "notification.dlq"
	FraudCheckDLQ       = "fraud-check.dlq"
	DLXExchange         = "banking.dlx"
	RoutingKeyCompleted = "transaction.completed"
)

// SetupTopology declares all exchanges, queues, and bindings on the given channel.
func SetupTopology(ch *amqp.Channel) error {
	// Dead Letter Exchange
	if err := ch.ExchangeDeclare(DLXExchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declaring DLX exchange: %w", err)
	}

	// Main topic exchange
	if err := ch.ExchangeDeclare(ExchangeName, ExchangeType, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declaring main exchange: %w", err)
	}

	// Notification DLQ
	if _, err := ch.QueueDeclare(NotificationDLQ, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declaring notification DLQ: %w", err)
	}
	if err := ch.QueueBind(NotificationDLQ, NotificationQueue, DLXExchange, false, nil); err != nil {
		return fmt.Errorf("binding notification DLQ: %w", err)
	}

	// Fraud Check DLQ
	if _, err := ch.QueueDeclare(FraudCheckDLQ, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declaring fraud-check DLQ: %w", err)
	}
	if err := ch.QueueBind(FraudCheckDLQ, FraudCheckQueue, DLXExchange, false, nil); err != nil {
		return fmt.Errorf("binding fraud-check DLQ: %w", err)
	}

	// Notification queue with DLX configured
	notifArgs := amqp.Table{
		"x-dead-letter-exchange":    DLXExchange,
		"x-dead-letter-routing-key": NotificationQueue,
	}
	if _, err := ch.QueueDeclare(NotificationQueue, true, false, false, false, notifArgs); err != nil {
		return fmt.Errorf("declaring notification queue: %w", err)
	}
	if err := ch.QueueBind(NotificationQueue, RoutingKeyCompleted, ExchangeName, false, nil); err != nil {
		return fmt.Errorf("binding notification queue: %w", err)
	}

	// Fraud-check queue with DLX configured
	fraudArgs := amqp.Table{
		"x-dead-letter-exchange":    DLXExchange,
		"x-dead-letter-routing-key": FraudCheckQueue,
	}
	if _, err := ch.QueueDeclare(FraudCheckQueue, true, false, false, false, fraudArgs); err != nil {
		return fmt.Errorf("declaring fraud-check queue: %w", err)
	}
	if err := ch.QueueBind(FraudCheckQueue, RoutingKeyCompleted, ExchangeName, false, nil); err != nil {
		return fmt.Errorf("binding fraud-check queue: %w", err)
	}

	return nil
}

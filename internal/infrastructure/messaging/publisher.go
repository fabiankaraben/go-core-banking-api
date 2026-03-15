package messaging

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// AmqpPublisher implements ports.MessagePublisher using RabbitMQ.
type AmqpPublisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// NewAmqpPublisher creates a publisher with an open channel.
func NewAmqpPublisher(conn *amqp.Connection) (*AmqpPublisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("opening amqp channel: %w", err)
	}
	return &AmqpPublisher{conn: conn, ch: ch}, nil
}

// Publish sends a message to the specified exchange with the given routing key.
func (p *AmqpPublisher) Publish(_ context.Context, exchange, routingKey string, body []byte) error {
	return p.ch.Publish(
		exchange,
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}

// Close releases the channel resource.
func (p *AmqpPublisher) Close() error {
	return p.ch.Close()
}

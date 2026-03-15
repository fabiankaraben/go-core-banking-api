package messaging

import (
	"context"
	"log"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
)

// OutboxPoller periodically reads unpublished outbox messages and publishes them.
type OutboxPoller struct {
	outboxRepo ports.OutboxRepository
	publisher  ports.MessagePublisher
	interval   time.Duration
}

// NewOutboxPoller creates a poller that runs every interval.
func NewOutboxPoller(repo ports.OutboxRepository, pub ports.MessagePublisher, interval time.Duration) *OutboxPoller {
	return &OutboxPoller{outboxRepo: repo, publisher: pub, interval: interval}
}

// Start runs the polling loop until the context is cancelled.
func (p *OutboxPoller) Start(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.poll(ctx)
		}
	}
}

func (p *OutboxPoller) poll(ctx context.Context) {
	messages, err := p.outboxRepo.FetchPending(ctx, 50)
	if err != nil {
		log.Printf("[outbox-poller] fetch error: %v", err)
		return
	}

	for _, msg := range messages {
		if err := p.publisher.Publish(ctx, msg.Exchange, msg.RoutingKey, msg.Payload); err != nil {
			log.Printf("[outbox-poller] publish error for msg %s: %v", msg.ID, err)
			if markErr := p.outboxRepo.MarkFailed(ctx, msg.ID); markErr != nil {
				log.Printf("[outbox-poller] mark-failed error: %v", markErr)
			}
			continue
		}
		if err := p.outboxRepo.MarkProcessed(ctx, msg.ID); err != nil {
			log.Printf("[outbox-poller] mark-processed error for msg %s: %v", msg.ID, err)
		}
	}
}

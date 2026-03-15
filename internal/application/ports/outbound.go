package ports

import (
	"context"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
)

// AccountRepository defines the outbound port for account persistence operations.
type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error
	GetByID(ctx context.Context, id string) (*domain.Account, error)
	UpdateBalanceAndVersion(ctx context.Context, account *domain.Account) error
}

// TransactionRepository defines the outbound port for transaction persistence operations.
type TransactionRepository interface {
	Create(ctx context.Context, tx *domain.Transaction) error
	GetByID(ctx context.Context, id string) (*domain.Transaction, error)
}

// OutboxRepository defines the outbound port for transactional outbox persistence.
type OutboxRepository interface {
	Save(ctx context.Context, msg *OutboxMessage) error
	FetchPending(ctx context.Context, limit int) ([]*OutboxMessage, error)
	MarkProcessed(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string) error
}

// OutboxMessage represents a message pending publication to the broker.
type OutboxMessage struct {
	ID          string
	Exchange    string
	RoutingKey  string
	Payload     []byte
	CreatedAt   time.Time
	ProcessedAt *time.Time
	RetryCount  int
}

// IdempotencyStore defines the outbound port for idempotency key management.
type IdempotencyStore interface {
	// SetNX sets the key with TTL only if it does not exist.
	// Returns true if the key was set (first occurrence), false if already exists.
	SetNX(ctx context.Context, key string, value string, ttl time.Duration) (bool, error)
	// Get retrieves the value associated with the idempotency key.
	Get(ctx context.Context, key string) (string, error)
}

// MessagePublisher defines the outbound port for publishing messages to the broker.
type MessagePublisher interface {
	Publish(ctx context.Context, exchange, routingKey string, body []byte) error
	Close() error
}

// UnitOfWork encapsulates a database transaction for atomic multi-step operations.
type UnitOfWork interface {
	Begin(ctx context.Context) (Transaction, error)
}

// Transaction represents an in-progress database transaction.
type Transaction interface {
	AccountRepo() AccountRepository
	TransactionRepo() TransactionRepository
	OutboxRepo() OutboxRepository
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

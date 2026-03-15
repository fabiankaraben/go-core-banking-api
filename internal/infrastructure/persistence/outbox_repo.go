package persistence

import (
	"context"
	"fmt"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxOutboxRepository is the PostgreSQL implementation of OutboxRepository.
type PgxOutboxRepository struct {
	db querier
}

// NewPgxOutboxRepository creates a repository backed by a connection pool.
func NewPgxOutboxRepository(db *pgxpool.Pool) *PgxOutboxRepository {
	return &PgxOutboxRepository{db: &poolQuerier{db}}
}

// newPgxOutboxRepositoryTx creates a repository backed by an active transaction.
func newPgxOutboxRepositoryTx(tx pgx.Tx) *PgxOutboxRepository {
	return &PgxOutboxRepository{db: &txQuerier{tx}}
}

// Save inserts a new outbox message.
func (r *PgxOutboxRepository) Save(ctx context.Context, msg *ports.OutboxMessage) error {
	sql := `
		INSERT INTO outbox_messages (id, exchange, routing_key, payload, created_at, retry_count)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, sql, msg.ID, msg.Exchange, msg.RoutingKey, msg.Payload, msg.CreatedAt, msg.RetryCount)
	if err != nil {
		return fmt.Errorf("saving outbox message: %w", err)
	}
	return nil
}

// FetchPending retrieves up to limit unprocessed outbox messages ordered by created_at.
func (r *PgxOutboxRepository) FetchPending(ctx context.Context, limit int) ([]*ports.OutboxMessage, error) {
	pool, ok := r.db.(*poolQuerier)
	if !ok {
		return nil, fmt.Errorf("FetchPending requires a pool connection")
	}
	sql := `
		SELECT id, exchange, routing_key, payload, created_at, retry_count
		FROM outbox_messages
		WHERE processed_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1`
	rows, err := pool.pool.Query(ctx, sql, limit)
	if err != nil {
		return nil, fmt.Errorf("fetching pending outbox messages: %w", err)
	}
	defer rows.Close()

	var messages []*ports.OutboxMessage
	for rows.Next() {
		msg := &ports.OutboxMessage{}
		if err := rows.Scan(&msg.ID, &msg.Exchange, &msg.RoutingKey, &msg.Payload, &msg.CreatedAt, &msg.RetryCount); err != nil {
			return nil, fmt.Errorf("scanning outbox message: %w", err)
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

// MarkProcessed sets processed_at on the outbox message.
func (r *PgxOutboxRepository) MarkProcessed(ctx context.Context, id string) error {
	pool, ok := r.db.(*poolQuerier)
	if !ok {
		return fmt.Errorf("MarkProcessed requires a pool connection")
	}
	_, err := pool.pool.Exec(ctx, `UPDATE outbox_messages SET processed_at = NOW() WHERE id = $1`, id)
	return err
}

// MarkFailed increments the retry counter.
func (r *PgxOutboxRepository) MarkFailed(ctx context.Context, id string) error {
	pool, ok := r.db.(*poolQuerier)
	if !ok {
		return fmt.Errorf("MarkFailed requires a pool connection")
	}
	_, err := pool.pool.Exec(ctx, `UPDATE outbox_messages SET retry_count = retry_count + 1 WHERE id = $1`, id)
	return err
}

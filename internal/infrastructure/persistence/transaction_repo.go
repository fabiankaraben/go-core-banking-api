package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxTransactionRepository is the PostgreSQL implementation of TransactionRepository.
type PgxTransactionRepository struct {
	db querier
}

// NewPgxTransactionRepository creates a repository backed by a connection pool.
func NewPgxTransactionRepository(db *pgxpool.Pool) *PgxTransactionRepository {
	return &PgxTransactionRepository{db: &poolQuerier{db}}
}

// newPgxTransactionRepositoryTx creates a repository backed by an active transaction.
func newPgxTransactionRepositoryTx(tx pgx.Tx) *PgxTransactionRepository {
	return &PgxTransactionRepository{db: &txQuerier{tx}}
}

// Create inserts a new transaction record.
func (r *PgxTransactionRepository) Create(ctx context.Context, t *domain.Transaction) error {
	sql := `
		INSERT INTO transactions (id, source_account_id, destination_account_id, amount, currency, status, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, sql,
		t.ID, t.SourceID, t.DestinationID, t.Amount, t.Currency, string(t.Status), t.IdempotencyKey, t.CreatedAt)
	if err != nil {
		return fmt.Errorf("inserting transaction: %w", err)
	}
	return nil
}

// GetByID retrieves a transaction by its UUID.
func (r *PgxTransactionRepository) GetByID(ctx context.Context, id string) (*domain.Transaction, error) {
	sql := `
		SELECT id, source_account_id, destination_account_id, amount, currency, status, idempotency_key, created_at
		FROM transactions WHERE id = $1`
	row := r.db.QueryRow(ctx, sql, id)

	var t domain.Transaction
	var status string
	err := row.Scan(&t.ID, &t.SourceID, &t.DestinationID, &t.Amount, &t.Currency, &status, &t.IdempotencyKey, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, fmt.Errorf("scanning transaction: %w", err)
	}
	t.Status = domain.TransactionStatus(status)
	return &t, nil
}

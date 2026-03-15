package persistence

import (
	"context"
	"fmt"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxUnitOfWork implements ports.UnitOfWork using pgx transactions.
type PgxUnitOfWork struct {
	pool *pgxpool.Pool
}

// NewPgxUnitOfWork creates a new PgxUnitOfWork.
func NewPgxUnitOfWork(pool *pgxpool.Pool) *PgxUnitOfWork {
	return &PgxUnitOfWork{pool: pool}
}

// Begin starts a new database transaction.
func (uow *PgxUnitOfWork) Begin(ctx context.Context) (ports.Transaction, error) {
	tx, err := uow.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return nil, fmt.Errorf("beginning pgx transaction: %w", err)
	}
	return &pgxTransaction{tx: tx}, nil
}

// pgxTransaction wraps a pgx.Tx and exposes scoped repositories.
type pgxTransaction struct {
	tx pgx.Tx
}

func (t *pgxTransaction) AccountRepo() ports.AccountRepository {
	return newPgxAccountRepositoryTx(t.tx)
}

func (t *pgxTransaction) TransactionRepo() ports.TransactionRepository {
	return newPgxTransactionRepositoryTx(t.tx)
}

func (t *pgxTransaction) OutboxRepo() ports.OutboxRepository {
	return newPgxOutboxRepositoryTx(t.tx)
}

func (t *pgxTransaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *pgxTransaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

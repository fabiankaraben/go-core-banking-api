package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxAccountRepository is the PostgreSQL implementation of AccountRepository.
type PgxAccountRepository struct {
	db querier
}

// querier abstracts both *pgxpool.Pool and pgx.Tx so repositories work in both contexts.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (interface{ RowsAffected() int64 }, error)
}

// NewPgxAccountRepository creates a repository backed by a connection pool.
func NewPgxAccountRepository(db *pgxpool.Pool) *PgxAccountRepository {
	return &PgxAccountRepository{db: &poolQuerier{db}}
}

// newPgxAccountRepositoryTx creates a repository backed by an active transaction.
func newPgxAccountRepositoryTx(tx pgx.Tx) *PgxAccountRepository {
	return &PgxAccountRepository{db: &txQuerier{tx}}
}

// Create inserts a new account record into the database.
func (r *PgxAccountRepository) Create(ctx context.Context, a *domain.Account) error {
	sql := `
		INSERT INTO accounts (id, customer_ref, balance, currency, status, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, sql,
		a.ID, a.CustomerRef, a.Balance, a.Currency, string(a.Status), a.Version, a.CreatedAt, a.UpdatedAt)
	if err != nil {
		return fmt.Errorf("inserting account: %w", err)
	}
	return nil
}

// GetByID retrieves an account by its UUID.
func (r *PgxAccountRepository) GetByID(ctx context.Context, id string) (*domain.Account, error) {
	sql := `
		SELECT id, customer_ref, balance, currency, status, version, created_at, updated_at
		FROM accounts WHERE id = $1`
	row := r.db.QueryRow(ctx, sql, id)

	var a domain.Account
	var status string
	err := row.Scan(&a.ID, &a.CustomerRef, &a.Balance, &a.Currency, &status, &a.Version, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("scanning account: %w", err)
	}
	a.Status = domain.AccountStatus(status)
	return &a, nil
}

// UpdateBalanceAndVersion applies an optimistic-lock UPDATE to the account.
// Returns ErrOptimisticLock if the version has been modified by a concurrent writer.
func (r *PgxAccountRepository) UpdateBalanceAndVersion(ctx context.Context, a *domain.Account) error {
	sql := `
		UPDATE accounts
		SET balance = $1, version = version + 1, updated_at = NOW()
		WHERE id = $2 AND version = $3`
	result, err := r.db.Exec(ctx, sql, a.Balance, a.ID, a.Version)
	if err != nil {
		return fmt.Errorf("updating account: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrOptimisticLock
	}
	a.Version++
	return nil
}

// poolQuerier wraps *pgxpool.Pool to satisfy the querier interface.
type poolQuerier struct{ pool *pgxpool.Pool }

func (p *poolQuerier) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return p.pool.QueryRow(ctx, sql, args...)
}

func (p *poolQuerier) Exec(ctx context.Context, sql string, args ...any) (interface{ RowsAffected() int64 }, error) {
	return p.pool.Exec(ctx, sql, args...)
}

// txQuerier wraps pgx.Tx to satisfy the querier interface.
type txQuerier struct{ tx pgx.Tx }

func (t *txQuerier) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return t.tx.QueryRow(ctx, sql, args...)
}

func (t *txQuerier) Exec(ctx context.Context, sql string, args ...any) (interface{ RowsAffected() int64 }, error) {
	return t.tx.Exec(ctx, sql, args...)
}

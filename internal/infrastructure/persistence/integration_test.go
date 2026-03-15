package persistence_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/fabiankaraben/go-core-banking-api/internal/infrastructure/persistence"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("banking_test"),
		tcpostgres.WithUsername("banking"),
		tcpostgres.WithPassword("banking"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = pgContainer.Terminate(ctx) })

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })

	// Run migrations
	_, filename, _, _ := runtime.Caller(0)
	migrationsPath := filepath.Join(filepath.Dir(filename), "../../../migrations")
	m, err := migrate.New("file://"+migrationsPath, connStr)
	require.NoError(t, err)
	err = m.Up()
	require.True(t, err == nil || err == migrate.ErrNoChange)

	return pool
}

func TestPgxAccountRepository_CreateAndGet(t *testing.T) {
	pool := setupTestDB(t)
	repo := persistence.NewPgxAccountRepository(pool)
	ctx := context.Background()

	acc := &domain.Account{
		ID:          "test-acc-001",
		CustomerRef: "cust-001",
		Balance:     decimal.NewFromFloat(1000),
		Currency:    "USD",
		Status:      domain.AccountStatusActive,
		Version:     1,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	err := repo.Create(ctx, acc)
	require.NoError(t, err)

	fetched, err := repo.GetByID(ctx, "test-acc-001")
	require.NoError(t, err)
	assert.Equal(t, acc.ID, fetched.ID)
	assert.Equal(t, acc.CustomerRef, fetched.CustomerRef)
	assert.Equal(t, "1000", fetched.Balance.String())
	assert.Equal(t, domain.AccountStatusActive, fetched.Status)
}

func TestPgxAccountRepository_GetByID_NotFound(t *testing.T) {
	pool := setupTestDB(t)
	repo := persistence.NewPgxAccountRepository(pool)

	_, err := repo.GetByID(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
}

func TestPgxAccountRepository_OptimisticLock(t *testing.T) {
	pool := setupTestDB(t)
	repo := persistence.NewPgxAccountRepository(pool)
	ctx := context.Background()

	acc := &domain.Account{
		ID:          "test-acc-lock",
		CustomerRef: "cust-lock",
		Balance:     decimal.NewFromFloat(500),
		Currency:    "USD",
		Status:      domain.AccountStatusActive,
		Version:     1,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	require.NoError(t, repo.Create(ctx, acc))

	// First update succeeds: acc.Version is 1 (as created), SQL checks WHERE version = 1
	// The method increments acc.Version to 2 on success.
	acc.Balance = decimal.NewFromFloat(400)
	require.NoError(t, repo.UpdateBalanceAndVersion(ctx, acc))
	assert.Equal(t, 2, acc.Version)

	// Stale version update fails: DB now has version=2, but stale uses version=1
	stale := &domain.Account{ID: "test-acc-lock", Balance: decimal.NewFromFloat(300), Version: 1}
	err := repo.UpdateBalanceAndVersion(ctx, stale)
	assert.ErrorIs(t, err, domain.ErrOptimisticLock)
}

func TestFullTransferFlow_Integration(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()

	accountRepo := persistence.NewPgxAccountRepository(pool)
	uow := persistence.NewPgxUnitOfWork(pool)

	src := &domain.Account{
		ID: "integ-src", CustomerRef: "cust-src",
		Balance: decimal.NewFromFloat(1000), Currency: "USD",
		Status: domain.AccountStatusActive, Version: 1,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	dst := &domain.Account{
		ID: "integ-dst", CustomerRef: "cust-dst",
		Balance: decimal.NewFromFloat(200), Currency: "USD",
		Status: domain.AccountStatusActive, Version: 1,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	require.NoError(t, accountRepo.Create(ctx, src))
	require.NoError(t, accountRepo.Create(ctx, dst))

	store := &inMemIdempotencyStore{keys: map[string]string{}}
	uc := usecases.NewTransferUseCase(uow, store)

	result, err := uc.Execute(ctx, usecases.TransferCommand{
		SourceAccountID:      "integ-src",
		DestinationAccountID: "integ-dst",
		Amount:               "300",
		Currency:             "USD",
		IdempotencyKey:       "integ-key-001",
	})
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionStatusCompleted, result.Transaction.Status)

	updSrc, err := accountRepo.GetByID(ctx, "integ-src")
	require.NoError(t, err)
	assert.Equal(t, "700", updSrc.Balance.String())

	updDst, err := accountRepo.GetByID(ctx, "integ-dst")
	require.NoError(t, err)
	assert.Equal(t, "500", updDst.Balance.String())
}

// inMemIdempotencyStore is a simple in-memory implementation for integration tests.
type inMemIdempotencyStore struct {
	keys map[string]string
}

func (s *inMemIdempotencyStore) SetNX(_ context.Context, key, value string, _ time.Duration) (bool, error) {
	if _, exists := s.keys[key]; exists {
		return false, nil
	}
	s.keys[key] = value
	return true, nil
}

func (s *inMemIdempotencyStore) Get(_ context.Context, key string) (string, error) {
	return s.keys[key], nil
}

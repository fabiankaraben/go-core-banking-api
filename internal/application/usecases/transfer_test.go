package usecases_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- In-memory stubs ---

type stubIdempotencyStore struct {
	keys map[string]string
}

func newStubIdempotencyStore() *stubIdempotencyStore {
	return &stubIdempotencyStore{keys: make(map[string]string)}
}

func (s *stubIdempotencyStore) SetNX(_ context.Context, key, value string, _ time.Duration) (bool, error) {
	if _, exists := s.keys[key]; exists {
		return false, nil
	}
	s.keys[key] = value
	return true, nil
}

func (s *stubIdempotencyStore) Get(_ context.Context, key string) (string, error) {
	return s.keys[key], nil
}

type stubAccountRepo struct {
	accounts map[string]*domain.Account
}

func newStubAccountRepo(accs ...*domain.Account) *stubAccountRepo {
	m := make(map[string]*domain.Account)
	for _, a := range accs {
		m[a.ID] = a
	}
	return &stubAccountRepo{accounts: m}
}

func (r *stubAccountRepo) Create(_ context.Context, a *domain.Account) error {
	r.accounts[a.ID] = a
	return nil
}

func (r *stubAccountRepo) GetByID(_ context.Context, id string) (*domain.Account, error) {
	a, ok := r.accounts[id]
	if !ok {
		return nil, domain.ErrAccountNotFound
	}
	copy := *a
	return &copy, nil
}

func (r *stubAccountRepo) UpdateBalanceAndVersion(_ context.Context, a *domain.Account) error {
	existing, ok := r.accounts[a.ID]
	if !ok {
		return domain.ErrAccountNotFound
	}
	if existing.Version != a.Version {
		return domain.ErrOptimisticLock
	}
	a.Version++
	r.accounts[a.ID] = a
	return nil
}

type stubTransactionRepo struct {
	transactions map[string]*domain.Transaction
}

func newStubTransactionRepo() *stubTransactionRepo {
	return &stubTransactionRepo{transactions: make(map[string]*domain.Transaction)}
}

func (r *stubTransactionRepo) Create(_ context.Context, t *domain.Transaction) error {
	r.transactions[t.ID] = t
	return nil
}

func (r *stubTransactionRepo) GetByID(_ context.Context, id string) (*domain.Transaction, error) {
	t, ok := r.transactions[id]
	if !ok {
		return nil, domain.ErrTransactionNotFound
	}
	return t, nil
}

type stubOutboxRepo struct{}

func (r *stubOutboxRepo) Save(_ context.Context, _ *ports.OutboxMessage) error { return nil }
func (r *stubOutboxRepo) FetchPending(_ context.Context, _ int) ([]*ports.OutboxMessage, error) {
	return nil, nil
}
func (r *stubOutboxRepo) MarkProcessed(_ context.Context, _ string) error { return nil }
func (r *stubOutboxRepo) MarkFailed(_ context.Context, _ string) error    { return nil }

// stubUnitOfWork always succeeds commit/rollback and delegates to in-memory repos.
type stubUnitOfWork struct {
	accountRepo     *stubAccountRepo
	transactionRepo *stubTransactionRepo
}

type stubTx struct {
	accountRepo     *stubAccountRepo
	transactionRepo *stubTransactionRepo
}

func (u *stubUnitOfWork) Begin(_ context.Context) (ports.Transaction, error) {
	return &stubTx{accountRepo: u.accountRepo, transactionRepo: u.transactionRepo}, nil
}

func (t *stubTx) AccountRepo() ports.AccountRepository         { return t.accountRepo }
func (t *stubTx) TransactionRepo() ports.TransactionRepository { return t.transactionRepo }
func (t *stubTx) OutboxRepo() ports.OutboxRepository           { return &stubOutboxRepo{} }
func (t *stubTx) Commit(_ context.Context) error               { return nil }
func (t *stubTx) Rollback(_ context.Context) error             { return nil }

// --- Tests ---

func makeAccount(id, balance string) *domain.Account {
	b, _ := decimal.NewFromString(balance)
	return &domain.Account{
		ID:       id,
		Balance:  b,
		Currency: "USD",
		Status:   domain.AccountStatusActive,
		Version:  1,
	}
}

func TestTransferUseCase_Success(t *testing.T) {
	src := makeAccount("src-001", "1000.00")
	dst := makeAccount("dst-001", "500.00")
	accountRepo := newStubAccountRepo(src, dst)
	uow := &stubUnitOfWork{accountRepo: accountRepo, transactionRepo: newStubTransactionRepo()}
	store := newStubIdempotencyStore()

	uc := usecases.NewTransferUseCase(uow, store)
	result, err := uc.Execute(context.Background(), usecases.TransferCommand{
		SourceAccountID:      "src-001",
		DestinationAccountID: "dst-001",
		Amount:               "200.00",
		Currency:             "USD",
		IdempotencyKey:       "key-001",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, domain.TransactionStatusCompleted, result.Transaction.Status)

	updatedSrc := accountRepo.accounts["src-001"]
	updatedDst := accountRepo.accounts["dst-001"]
	assert.Equal(t, "800", updatedSrc.Balance.String())
	assert.Equal(t, "700", updatedDst.Balance.String())
}

func TestTransferUseCase_InsufficientFunds(t *testing.T) {
	src := makeAccount("src-001", "50.00")
	dst := makeAccount("dst-001", "500.00")
	uow := &stubUnitOfWork{
		accountRepo:     newStubAccountRepo(src, dst),
		transactionRepo: newStubTransactionRepo(),
	}
	uc := usecases.NewTransferUseCase(uow, newStubIdempotencyStore())

	_, err := uc.Execute(context.Background(), usecases.TransferCommand{
		SourceAccountID:      "src-001",
		DestinationAccountID: "dst-001",
		Amount:               "100.00",
		Currency:             "USD",
		IdempotencyKey:       "key-002",
	})

	assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
}

func TestTransferUseCase_SameAccount(t *testing.T) {
	uc := usecases.NewTransferUseCase(
		&stubUnitOfWork{accountRepo: newStubAccountRepo(), transactionRepo: newStubTransactionRepo()},
		newStubIdempotencyStore(),
	)
	_, err := uc.Execute(context.Background(), usecases.TransferCommand{
		SourceAccountID:      "acc-001",
		DestinationAccountID: "acc-001",
		Amount:               "100",
		IdempotencyKey:       "key-003",
	})
	assert.ErrorIs(t, err, domain.ErrSameAccount)
}

func TestTransferUseCase_IdempotencyKeyConflict(t *testing.T) {
	src := makeAccount("src-001", "1000.00")
	dst := makeAccount("dst-001", "500.00")
	uow := &stubUnitOfWork{
		accountRepo:     newStubAccountRepo(src, dst),
		transactionRepo: newStubTransactionRepo(),
	}
	store := newStubIdempotencyStore()
	uc := usecases.NewTransferUseCase(uow, store)

	cmd := usecases.TransferCommand{
		SourceAccountID:      "src-001",
		DestinationAccountID: "dst-001",
		Amount:               "10",
		Currency:             "USD",
		IdempotencyKey:       "key-dupe",
	}

	_, err := uc.Execute(context.Background(), cmd)
	require.NoError(t, err)

	_, err = uc.Execute(context.Background(), cmd)
	assert.ErrorIs(t, err, domain.ErrIdempotencyKeyConflict)
}

func TestTransferUseCase_InvalidAmount(t *testing.T) {
	uc := usecases.NewTransferUseCase(
		&stubUnitOfWork{accountRepo: newStubAccountRepo(), transactionRepo: newStubTransactionRepo()},
		newStubIdempotencyStore(),
	)
	_, err := uc.Execute(context.Background(), usecases.TransferCommand{
		SourceAccountID:      "src-001",
		DestinationAccountID: "dst-001",
		Amount:               "-50",
		IdempotencyKey:       "key-neg",
	})
	assert.True(t, errors.Is(err, domain.ErrInvalidAmount))
}

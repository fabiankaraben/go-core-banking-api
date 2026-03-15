package usecases

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/shopspring/decimal"
)

const (
	transactionExchange    = "banking.events"
	transactionRoutingKey  = "transaction.completed"
	idempotencyKeyTTL      = 24 * time.Hour
)

// TransferCommand carries the input for a transfer operation.
type TransferCommand struct {
	SourceAccountID      string `json:"source_account_id"`
	DestinationAccountID string `json:"destination_account_id"`
	Amount               string `json:"amount"`
	Currency             string `json:"currency"`
	IdempotencyKey       string `json:"-"`
}

// TransferResult carries the output of a successful transfer.
type TransferResult struct {
	Transaction *domain.Transaction `json:"transaction"`
}

// TransferUseCase handles the atomic transfer of funds between two accounts.
type TransferUseCase struct {
	uow              ports.UnitOfWork
	idempotencyStore ports.IdempotencyStore
}

// NewTransferUseCase constructs a new TransferUseCase.
func NewTransferUseCase(uow ports.UnitOfWork, store ports.IdempotencyStore) *TransferUseCase {
	return &TransferUseCase{uow: uow, idempotencyStore: store}
}

// Execute performs an atomic, idempotent transfer between two accounts.
func (uc *TransferUseCase) Execute(ctx context.Context, cmd TransferCommand) (*TransferResult, error) {
	if cmd.SourceAccountID == cmd.DestinationAccountID {
		return nil, domain.ErrSameAccount
	}

	amount, err := decimal.NewFromString(cmd.Amount)
	if err != nil || amount.LessThanOrEqual(decimal.Zero) {
		return nil, domain.ErrInvalidAmount
	}

	// Idempotency check: reject duplicate requests within TTL.
	ok, err := uc.idempotencyStore.SetNX(ctx, cmd.IdempotencyKey, "processing", idempotencyKeyTTL)
	if err != nil {
		return nil, fmt.Errorf("checking idempotency key: %w", err)
	}
	if !ok {
		return nil, domain.ErrIdempotencyKeyConflict
	}

	tx, err := uc.uow.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	src, err := tx.AccountRepo().GetByID(ctx, cmd.SourceAccountID)
	if err != nil {
		return nil, fmt.Errorf("fetching source account: %w", err)
	}

	dst, err := tx.AccountRepo().GetByID(ctx, cmd.DestinationAccountID)
	if err != nil {
		return nil, fmt.Errorf("fetching destination account: %w", err)
	}

	if src.Currency != dst.Currency {
		return nil, domain.ErrCurrencyMismatch
	}

	if err := src.Debit(amount); err != nil {
		return nil, err
	}
	if err := dst.Credit(amount); err != nil {
		return nil, err
	}

	// Optimistic locking: version must not have changed since we read.
	if err := tx.AccountRepo().UpdateBalanceAndVersion(ctx, src); err != nil {
		return nil, fmt.Errorf("updating source account: %w", err)
	}
	if err := tx.AccountRepo().UpdateBalanceAndVersion(ctx, dst); err != nil {
		return nil, fmt.Errorf("updating destination account: %w", err)
	}

	transaction := &domain.Transaction{
		ID:             newUUID(),
		SourceID:       cmd.SourceAccountID,
		DestinationID:  cmd.DestinationAccountID,
		Amount:         amount,
		Currency:       cmd.Currency,
		Status:         domain.TransactionStatusCompleted,
		IdempotencyKey: cmd.IdempotencyKey,
		CreatedAt:      time.Now().UTC(),
	}

	if err := tx.TransactionRepo().Create(ctx, transaction); err != nil {
		return nil, fmt.Errorf("creating transaction record: %w", err)
	}

	// Transactional Outbox: persist the message intent atomically with the transaction.
	msg := domain.TransactionCompletedMessage{
		TransactionID:  transaction.ID,
		SourceID:       transaction.SourceID,
		DestinationID:  transaction.DestinationID,
		Amount:         transaction.Amount,
		Currency:       transaction.Currency,
		IdempotencyKey: transaction.IdempotencyKey,
		OccurredAt:     transaction.CreatedAt,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshalling outbox message: %w", err)
	}

	outboxMsg := &ports.OutboxMessage{
		ID:         newUUID(),
		Exchange:   transactionExchange,
		RoutingKey: transactionRoutingKey,
		Payload:    payload,
		CreatedAt:  time.Now().UTC(),
	}
	if err := tx.OutboxRepo().Save(ctx, outboxMsg); err != nil {
		return nil, fmt.Errorf("saving outbox message: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return &TransferResult{Transaction: transaction}, nil
}

package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// TransactionStatus represents the outcome of a transaction.
type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "COMPLETED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
)

// Transaction represents a completed or failed money movement between two accounts.
type Transaction struct {
	ID            string            `json:"id"`
	SourceID      string            `json:"source_account_id"`
	DestinationID string            `json:"destination_account_id"`
	Amount        decimal.Decimal   `json:"amount"`
	Currency      string            `json:"currency"`
	Status        TransactionStatus `json:"status"`
	IdempotencyKey string           `json:"idempotency_key"`
	CreatedAt     time.Time         `json:"created_at"`
}

// TransactionCompletedMessage is the payload published to RabbitMQ after a successful transfer.
type TransactionCompletedMessage struct {
	TransactionID  string          `json:"transaction_id"`
	SourceID       string          `json:"source_account_id"`
	DestinationID  string          `json:"destination_account_id"`
	Amount         decimal.Decimal `json:"amount"`
	Currency       string          `json:"currency"`
	IdempotencyKey string          `json:"idempotency_key"`
	OccurredAt     time.Time       `json:"occurred_at"`
}

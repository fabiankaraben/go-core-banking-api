package domain

import "errors"

var (
	ErrAccountNotFound        = errors.New("account not found")
	ErrInsufficientFunds      = errors.New("insufficient funds")
	ErrInvalidAmount          = errors.New("invalid amount: must be a positive number")
	ErrAccountBlocked         = errors.New("account is blocked")
	ErrSameAccount            = errors.New("source and destination accounts must be different")
	ErrCurrencyMismatch       = errors.New("currency mismatch between accounts")
	ErrOptimisticLock         = errors.New("concurrent update detected, please retry")
	ErrIdempotencyKeyConflict = errors.New("duplicate request: idempotency key already processed")
	ErrTransactionNotFound    = errors.New("transaction not found")
)

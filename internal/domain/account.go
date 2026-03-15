package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// AccountStatus represents the lifecycle state of an account.
type AccountStatus string

const (
	AccountStatusActive  AccountStatus = "ACTIVE"
	AccountStatusBlocked AccountStatus = "BLOCKED"
)

// Account is the core banking account entity.
type Account struct {
	ID               string          `json:"id"`
	CustomerRef      string          `json:"customer_ref"`
	Balance          decimal.Decimal `json:"balance"`
	Currency         string          `json:"currency"`
	Status           AccountStatus   `json:"status"`
	Version          int             `json:"version"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// IsActive returns true if the account is in ACTIVE status.
func (a *Account) IsActive() bool {
	return a.Status == AccountStatusActive
}

// CanDebit checks if the account has sufficient funds for the given amount.
func (a *Account) CanDebit(amount decimal.Decimal) bool {
	return a.IsActive() && a.Balance.GreaterThanOrEqual(amount)
}

// Debit subtracts the amount from the account balance.
// It returns ErrInsufficientFunds if funds are insufficient, or ErrAccountBlocked if blocked.
func (a *Account) Debit(amount decimal.Decimal) error {
	if !a.IsActive() {
		return ErrAccountBlocked
	}
	if !a.Balance.GreaterThanOrEqual(amount) {
		return ErrInsufficientFunds
	}
	a.Balance = a.Balance.Sub(amount)
	return nil
}

// Credit adds the amount to the account balance.
// It returns ErrAccountBlocked if the account is not active.
func (a *Account) Credit(amount decimal.Decimal) error {
	if !a.IsActive() {
		return ErrAccountBlocked
	}
	a.Balance = a.Balance.Add(amount)
	return nil
}

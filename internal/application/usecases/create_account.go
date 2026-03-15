package usecases

import (
	"context"
	"fmt"
	"time"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/shopspring/decimal"
)

// CreateAccountCommand carries the input data for account creation.
type CreateAccountCommand struct {
	CustomerRef     string `json:"customer_ref"`
	InitialDeposit  string `json:"initial_deposit"`
	Currency        string `json:"currency"`
}

// CreateAccountResult carries the output data after account creation.
type CreateAccountResult struct {
	Account *domain.Account `json:"account"`
}

// CreateAccountUseCase handles the creation of a new bank account.
type CreateAccountUseCase struct {
	accountRepo ports.AccountRepository
}

// NewCreateAccountUseCase constructs a new CreateAccountUseCase.
func NewCreateAccountUseCase(repo ports.AccountRepository) *CreateAccountUseCase {
	return &CreateAccountUseCase{accountRepo: repo}
}

// Execute validates input and persists a new Account entity.
func (uc *CreateAccountUseCase) Execute(ctx context.Context, cmd CreateAccountCommand) (*CreateAccountResult, error) {
	if cmd.CustomerRef == "" {
		return nil, fmt.Errorf("customer_ref is required")
	}
	if cmd.Currency == "" {
		return nil, fmt.Errorf("currency is required")
	}

	deposit := decimal.Zero
	if cmd.InitialDeposit != "" {
		var err error
		deposit, err = decimal.NewFromString(cmd.InitialDeposit)
		if err != nil || deposit.LessThan(decimal.Zero) {
			return nil, domain.ErrInvalidAmount
		}
	}

	now := time.Now().UTC()
	account := &domain.Account{
		ID:          newUUID(),
		CustomerRef: cmd.CustomerRef,
		Balance:     deposit,
		Currency:    cmd.Currency,
		Status:      domain.AccountStatusActive,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := uc.accountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("creating account: %w", err)
	}

	return &CreateAccountResult{Account: account}, nil
}

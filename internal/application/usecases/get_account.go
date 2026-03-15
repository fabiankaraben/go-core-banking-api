package usecases

import (
	"context"
	"fmt"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/ports"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
)

// GetAccountUseCase retrieves a single account by its ID.
type GetAccountUseCase struct {
	accountRepo ports.AccountRepository
}

// NewGetAccountUseCase constructs a new GetAccountUseCase.
func NewGetAccountUseCase(repo ports.AccountRepository) *GetAccountUseCase {
	return &GetAccountUseCase{accountRepo: repo}
}

// Execute fetches the account or returns ErrAccountNotFound.
func (uc *GetAccountUseCase) Execute(ctx context.Context, id string) (*domain.Account, error) {
	if id == "" {
		return nil, fmt.Errorf("account id is required")
	}
	account, err := uc.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("getting account: %w", err)
	}
	return account, nil
}

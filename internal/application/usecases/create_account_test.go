package usecases_test

import (
	"context"
	"testing"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateAccountUseCase_Success(t *testing.T) {
	repo := newStubAccountRepo()
	uc := usecases.NewCreateAccountUseCase(repo)

	result, err := uc.Execute(context.Background(), usecases.CreateAccountCommand{
		CustomerRef:    "cust-123",
		InitialDeposit: "500.00",
		Currency:       "USD",
	})

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.NotEmpty(t, result.Account.ID)
	assert.Equal(t, "cust-123", result.Account.CustomerRef)
	assert.Equal(t, "500", result.Account.Balance.String())
	assert.Equal(t, domain.AccountStatusActive, result.Account.Status)
}

func TestCreateAccountUseCase_ZeroDeposit(t *testing.T) {
	repo := newStubAccountRepo()
	uc := usecases.NewCreateAccountUseCase(repo)

	result, err := uc.Execute(context.Background(), usecases.CreateAccountCommand{
		CustomerRef:    "cust-456",
		InitialDeposit: "0",
		Currency:       "USD",
	})

	require.NoError(t, err)
	assert.Equal(t, "0", result.Account.Balance.String())
}

func TestCreateAccountUseCase_MissingCustomerRef(t *testing.T) {
	repo := newStubAccountRepo()
	uc := usecases.NewCreateAccountUseCase(repo)

	_, err := uc.Execute(context.Background(), usecases.CreateAccountCommand{
		Currency: "USD",
	})
	assert.Error(t, err)
}

func TestCreateAccountUseCase_MissingCurrency(t *testing.T) {
	repo := newStubAccountRepo()
	uc := usecases.NewCreateAccountUseCase(repo)

	_, err := uc.Execute(context.Background(), usecases.CreateAccountCommand{
		CustomerRef: "cust-789",
	})
	assert.Error(t, err)
}

func TestCreateAccountUseCase_InvalidDeposit(t *testing.T) {
	repo := newStubAccountRepo()
	uc := usecases.NewCreateAccountUseCase(repo)

	_, err := uc.Execute(context.Background(), usecases.CreateAccountCommand{
		CustomerRef:    "cust-999",
		InitialDeposit: "not-a-number",
		Currency:       "USD",
	})
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

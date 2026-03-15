package httpinfra

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/go-chi/chi/v5"
)

// AccountHandler groups handlers for account-related endpoints.
type AccountHandler struct {
	createUC *usecases.CreateAccountUseCase
	getUC    *usecases.GetAccountUseCase
}

// NewAccountHandler creates a new AccountHandler.
func NewAccountHandler(createUC *usecases.CreateAccountUseCase, getUC *usecases.GetAccountUseCase) *AccountHandler {
	return &AccountHandler{createUC: createUC, getUC: getUC}
}

// CreateAccount godoc
// @Summary      Create a bank account
// @Description  Creates a new bank account with an optional initial deposit
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        request  body      usecases.CreateAccountCommand  true  "Account creation payload"
// @Success      201      {object}  usecases.CreateAccountResult
// @Failure      400      {object}  ErrorResponse
// @Failure      500      {object}  ErrorResponse
// @Router       /accounts [post]
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var cmd usecases.CreateAccountCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	result, err := h.createUC.Execute(r.Context(), cmd)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidAmount) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// GetAccount godoc
// @Summary      Get account details
// @Description  Retrieves account details and current balance by ID
// @Tags         accounts
// @Produce      json
// @Param        id  path      string  true  "Account UUID"
// @Success      200  {object}  domain.Account
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /accounts/{id} [get]
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	account, err := h.getUC.Execute(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, account)
}

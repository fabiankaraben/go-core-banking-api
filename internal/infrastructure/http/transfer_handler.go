package httpinfra

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fabiankaraben/go-core-banking-api/internal/application/usecases"
	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
)

// TransferHandler groups handlers for transfer-related endpoints.
type TransferHandler struct {
	transferUC *usecases.TransferUseCase
}

// NewTransferHandler creates a new TransferHandler.
func NewTransferHandler(transferUC *usecases.TransferUseCase) *TransferHandler {
	return &TransferHandler{transferUC: transferUC}
}

// CreateTransfer godoc
// @Summary      Transfer funds between accounts
// @Description  Atomically moves money from source to destination account. Requires Idempotency-Key header.
// @Tags         transfers
// @Accept       json
// @Produce      json
// @Param        Idempotency-Key  header    string                      true  "Unique key to prevent duplicate transfers"
// @Param        request          body      usecases.TransferCommand    true  "Transfer payload"
// @Success      201              {object}  usecases.TransferResult
// @Failure      400              {object}  ErrorResponse
// @Failure      409              {object}  ErrorResponse
// @Failure      422              {object}  ErrorResponse
// @Failure      500              {object}  ErrorResponse
// @Router       /transfers [post]
func (h *TransferHandler) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	var cmd usecases.TransferCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	cmd.IdempotencyKey = r.Header.Get("Idempotency-Key")

	result, err := h.transferUC.Execute(r.Context(), cmd)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrIdempotencyKeyConflict):
			writeError(w, http.StatusConflict, err.Error())
		case errors.Is(err, domain.ErrSameAccount),
			errors.Is(err, domain.ErrInvalidAmount),
			errors.Is(err, domain.ErrCurrencyMismatch):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrInsufficientFunds),
			errors.Is(err, domain.ErrAccountBlocked):
			writeError(w, http.StatusUnprocessableEntity, err.Error())
		case errors.Is(err, domain.ErrAccountNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrOptimisticLock):
			writeError(w, http.StatusConflict, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

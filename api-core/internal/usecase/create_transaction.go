package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/eubrunocase/cronos/api-core/internal/domain/transaction"
	"github.com/eubrunocase/cronos/api-core/internal/infra/messaging"
	"github.com/google/uuid"
)

type DomainError struct {
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

type CreateTransactionInput struct {
	IdempotencyKey string
	PayerID        uuid.UUID
	PayeeID        uuid.UUID
	Amount         float64
	Currency       string
	PaymentMethod  string
	Metadata       map[string]interface{}
}

type CreateTransactionOutput struct {
	Transaction    *transaction.Transaction
	AlreadyExisted bool
}

type CreateTransaction struct {
	repo      transaction.Repository
	publisher messaging.Publisher
}

func NewCreateTransaction(repo transaction.Repository, publisher messaging.Publisher) *CreateTransaction {
	return &CreateTransaction{
		repo:      repo,
		publisher: publisher,
	}
}

func (uc *CreateTransaction) Execute(ctx context.Context, input CreateTransactionInput) (*CreateTransactionOutput, error) {
	if input.PayerID == input.PayeeID {
		return nil, &DomainError{
			Code:    "INVALID_PARTIES",
			Message: "payer and payee must be different",
		}
	}
	if input.Amount <= 0 {
		return nil, &DomainError{
			Code:    "INVALID AMOUNT",
			Message: "amount must be greater than zero",
		}
	}
	validCurrencies := map[string]bool{"BRL": true, "USD": true}
	if !validCurrencies[input.Currency] {
		return nil, &DomainError{
			Code:    "INVALID_CURRENCY",
			Message: "currency must be BRL or USD",
		}
	}

	existing, err := uc.repo.FindByIdempotencyKey(ctx, input.IdempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("error checking idempotency key: %w", err)
	}
	if existing != nil {
		return &CreateTransactionOutput{
			Transaction:    existing,
			AlreadyExisted: true,
		}, nil
	}

	t := &transaction.Transaction{
		ID:             uuid.New(),
		IdempotencyKey: input.IdempotencyKey,
		PayerID:        input.PayerID,
		PayeeID:        input.PayeeID,
		Amount:         input.Amount,
		Currency:       input.Currency,
		Status:         transaction.StatusPending,
		PaymentMethod:  input.PaymentMethod,
		Metadata:       input.Metadata,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := uc.repo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("error persisting transaction: %w", err)
	}

	payload := map[string]interface{}{
		"transaction_id": t.ID,
		"payer_id":       t.PayerID,
		"payee_id":       t.PayeeID,
		"amount":         t.Amount,
		"currency":       t.Currency,
		"payment_method": t.PaymentMethod,
		"timestamp":      t.CreatedAt.Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("error marshaling message payload: %w", err)
	}

	if err := uc.publisher.Publish(ctx, "fraud_check", body); err != nil {
		return nil, fmt.Errorf("error publishing to fraud.check: %w", err)
	}

	return &CreateTransactionOutput{
		Transaction:    t,
		AlreadyExisted: false,
	}, nil
}

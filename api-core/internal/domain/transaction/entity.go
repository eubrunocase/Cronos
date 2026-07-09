package transaction

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const(
	StatusPending		Status = "PENDING"
	StatusFraudCheck 	Status = "FRAUD_CHECK"
	StatusApproved		Status = "APPROVED"
	StatusBlocked		Status = "BLOCKED"
	StatusProcessing	Status = "PROCESSING"
	StatusCompleted		Status = "COMPLETED"
	StatusFailed		Status = "FAILED"
)

type Transaction struct {
	ID 				uuid.UUID
	IdempotencyKey	string
	PayerID 		uuid.UUID
	PayeeID			uuid.UUID
	Amount 			float64
	Currency		string
	Status			Status
	PaymentMethod	string
	Metadata		map[string]interface{}
	CreatedAt		time.Time
	UpdatedAt		time.Time
}
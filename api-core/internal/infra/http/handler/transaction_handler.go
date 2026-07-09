package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/eubrunocase/cronos/api-core/internal/domain/transaction"
	"github.com/eubrunocase/cronos/api-core/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TransactionHandler struct {
	createTx *usecase.CreateTransaction
	repo     transaction.Repository
}

func NewTransactionHandler(createTx *usecase.CreateTransaction, repo transaction.Repository) *TransactionHandler {
	return &TransactionHandler{
		createTx: createTx,
		repo:     repo,
	}
}

type CreateTransactionRequest struct {
	IdempotencyKey string                 `json:"idempotency_key" 	binding:"required"`
	PayerID        string                 `json:"payer_id"			binding:"required,uuid"`
	PayeeID        string                 `json:"payee_id"			binding:"required,uuid"`
	Amount         float64                `json:"amount"				binding:"required,gt=0"`
	Currency       string                 `json:"currency"			binding:"required,len=3"`
	PaymentMethod  string                 `json:"payment_method"		binding:"required"`
	Metadata       map[string]interface{} `json:"metadata"`
}

func (h *TransactionHandler) Create(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payerID, _ := uuid.Parse(req.PayerID)
	payeeID, _ := uuid.Parse(req.PayeeID)

	input := usecase.CreateTransactionInput{
		IdempotencyKey: req.IdempotencyKey,
		PayerID:        payerID,
		PayeeID:        payeeID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		PaymentMethod:  req.PaymentMethod,
		Metadata:       req.Metadata,
	}

	output, err := h.createTx.Execute(c.Request.Context(), input)
	if err != nil {
		log.Printf("Error creating transaction: %v", err)
		var domainErr *usecase.DomainError
		if errors.As(err, &domainErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": domainErr.Message,
				"code":  domainErr.Code,
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	if output.AlreadyExisted {
		c.JSON(http.StatusOK, output.Transaction)
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"transaction_id": output.Transaction.ID,
		"status":         output.Transaction.Status,
		"message":        "Transaction received and queued for processing",
	})
}

func (h *TransactionHandler) GetById(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction id"})
		return
	}

	t, err := h.repo.FindByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	if t == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
		return
	}

	c.JSON(http.StatusOK, t)
}

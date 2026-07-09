package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/eubrunocase/cronos/api-core/config"
	"github.com/eubrunocase/cronos/api-core/internal/domain/transaction"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(cfg config.DatabaseConfig) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?search_path=%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.Schema,
	)
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to reach database: %w", err)
	}

	return pool, nil
}

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

func (r *TransactionRepository) Create(ctx context.Context, t *transaction.Transaction) error {
	query := `
			INSERT INTO transactions
				(id, idempotency_key, payer_id, payee_id, amount, currency, status, payment_method, metadata, created_at, updated_at)
			VALUES
				($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
			`

	metadataJSON, err := json.Marshal(t.Metadata)
	if err != nil {
		return fmt.Errorf("error marshalling metadata: %w", err)
	}

	_, err = r.pool.Exec(ctx, query,
		t.ID,
		t.IdempotencyKey,
		t.PayerID,
		t.PayeeID,
		t.Amount,
		t.Currency,
		string(t.Status),
		t.PaymentMethod,
		metadataJSON,
	)
	if err != nil {
		return fmt.Errorf("error inserting transaction: %w", err)
	}
	return nil
}

func (r *TransactionRepository) FindByID(ctx context.Context, id uuid.UUID) (*transaction.Transaction, error) {
	query := `
			SELECT id, idempotency_key, payer_id, payee_id, amount, currency,
					status, payment_method, metadata, created_at, update_at
					FROM transactions
					WHERE id = $1
			`

	row := r.pool.QueryRow(ctx, query, id)
	return scanTransaction(row)
}

func (r *TransactionRepository) FindByIdempotencyKey(ctx context.Context, key string) (*transaction.Transaction, error) {
	query := `
        SELECT id, idempotency_key, payer_id, payee_id, amount, currency,
               status, payment_method, metadata, created_at, updated_at
        FROM transactions
        WHERE idempotency_key = $1
    `

	row := r.pool.QueryRow(ctx, query, key)
	return scanTransaction(row)
}

func scanTransaction(row pgx.Row) (*transaction.Transaction, error) {
	var t transaction.Transaction
	var metadataJSON []byte
	var status string

	err := row.Scan(
		&t.ID,
		&t.IdempotencyKey,
		&t.PayerID,
		&t.PayeeID,
		&t.Amount,
		&t.Currency,
		&status,
		&t.PaymentMethod,
		&metadataJSON,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("error scanning transaction: %w", err)
	}

	t.Status = transaction.Status(status)

	if err := json.Unmarshal(metadataJSON, &t.Metadata); err != nil {
		return nil, fmt.Errorf("error unmarshaling metadata: %w", err)
	}

	return &t, nil
}

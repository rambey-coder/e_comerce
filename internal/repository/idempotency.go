package repository

import (
	"context"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *Repository) AcquireLock(ctx context.Context, key string, db DBTX) error {
	query := `SELECT pg_advisory_xact_lock(hashtext($1))`

	_, err := db.Exec(ctx, query, key)
	return err
}

func (r *Repository) GetIdempotency(ctx context.Context, key string, db DBTX) (*model.IdempotencyKey, error) {
	result := model.IdempotencyKey{}

	query := `
		SELECT 
			key,
			request_hash,
			user_id,
			response_body,
			response_status,
			created_at
		FROM idempotency_keys
		WHERE key = $1`

	err := db.QueryRow(ctx, query, key).Scan(&result.Key, &result.RequestHash, &result.UserId, &result.ResponseBody, &result.ResponseStatus, &result.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &result, nil
}

func (r *Repository) SaveIdempotency(ctx context.Context, key string, idempotency *model.IdempotencyKey, db DBTX) ([]byte, error) {
	query := `
		INSERT INTO idempotency_keys 
			(key, request_hash, user_id, response_body, response_status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING response_body`

	var storedBody []byte
	err := db.QueryRow(ctx, query, key, idempotency.RequestHash, idempotency.UserId, idempotency.ResponseBody, idempotency.ResponseStatus, idempotency.CreatedAt).Scan(&storedBody)
	if err != nil {
		return nil, err
	}
	return storedBody, nil
}

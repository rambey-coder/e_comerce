package repository

import (
	"context"
	"e_comerce/internal/apperror"
	"e_comerce/internal/model"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *Repository) CreateUser(ctx context.Context, req model.UserRequest, pswrd_hash string) (*model.User, error) {
	user := &model.User{}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
	INSERT INTO users (first_name, last_name, email, password_hash, role)
	VALUES($1, $2, $3, $4, $5)
	RETURNING id, first_name, last_name, email, password_hash, role, created_at
	`

	err = tx.QueryRow(ctx, query, req.FirstName, req.LastName, req.Email, pswrd_hash, req.Role).Scan(

		&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
				return nil, apperror.ErrEmailTaken
			}

			if pgErr.ConstraintName == "users_role_check" {
				return nil, apperror.ErrInvalidRole
			}

		}
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	return user, nil

}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	user := &model.User{}

	query := `
	SELECT id, first_name, last_name, email, password_hash, role, created_at
	FROM users
	WHERE email = $1
	`

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrInvalidCredentials
		}
		return nil, err
	}

	return user, nil
}

func (r *Repository) GetUserById(ctx context.Context, id int64) (*model.User, error) {
	user := &model.User{}

	query := `
	SELECT id, first_name, last_name, email, password_hash, role, created_at
	FROM users
	WHERE id = $1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

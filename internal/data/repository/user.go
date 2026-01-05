package repository

import (
	"context"
	"session-23/internal/data/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryUser struct {
	db *pgxpool.Pool
}

func NewRepositoryUser(db *pgxpool.Pool) *RepositoryUser {
	return &RepositoryUser{db: db}
}

func (r *RepositoryUser) GetUserByUsername(ctx context.Context, username string) (*entity.User, error) {
	const q = `
		SELECT id, username, password, email, created_at, updated_at
		FROM users
		WHERE username = $1
		LIMIT 1;
	`

	var user entity.User
	err := r.db.QueryRow(ctx, q, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *RepositoryUser) CreateUser(ctx context.Context, user *entity.User) error {
	const q = `
		INSERT INTO users (username, password, email, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, created_at, updated_at;
	`

	return r.db.QueryRow(ctx, q, user.Username, user.Password, user.Email).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
}

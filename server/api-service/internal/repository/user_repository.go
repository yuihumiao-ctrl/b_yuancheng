package repository

import (
	"context"
	"database/sql"
	"fmt"

	"bilibili-watch-party/api-service/internal/models"

	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (id, username, avatar_url, bilibili_uid)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		user.ID, user.Username, user.AvatarURL, user.BilibiliUID,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *UserRepository) GetByID(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	query := `
		SELECT id, username, avatar_url, bilibili_uid, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID, &user.Username, &user.AvatarURL, &user.BilibiliUID,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}

	return user, err
}

func (r *UserRepository) GetByBilibiliUID(ctx context.Context, bilibiliUID string) (*models.User, error) {
	query := `
		SELECT id, username, avatar_url, bilibili_uid, created_at, updated_at
		FROM users
		WHERE bilibili_uid = $1
	`

	user := &models.User{}
	err := r.db.QueryRowContext(ctx, query, bilibiliUID).Scan(
		&user.ID, &user.Username, &user.AvatarURL, &user.BilibiliUID,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}

	return user, err
}

func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	query := `
		UPDATE users
		SET username = $1, avatar_url = $2, bilibili_uid = $3
		WHERE id = $4
	`

	result, err := r.db.ExecContext(ctx, query,
		user.Username, user.AvatarURL, user.BilibiliUID, user.ID,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TokenRepository defines data operations on the refresh_tokens table.
type TokenRepository interface {
	Create(ctx context.Context, params CreateTokenParams) (*RefreshToken, error)
	GetByHash(ctx context.Context, hash string) (*RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

// CreateTokenParams holds fields required for a new refresh token record.
type CreateTokenParams struct {
	UserID    uuid.UUID
	TokenHash string // SHA-256 hex of plaintext
	DeviceID  *uuid.UUID
	ExpiresAt time.Time
}

// ─── PostgreSQL implementation ────────────────────────────────────────────────

type postgresTokenRepo struct {
	db *pgxpool.Pool
}

// NewTokenRepository returns a PostgreSQL-backed TokenRepository.
func NewTokenRepository(db *pgxpool.Pool) TokenRepository {
	return &postgresTokenRepo{db: db}
}

const tokenColumns = `id, user_id, token_hash, device_id, expires_at, revoked_at, created_at`

func scanToken(row pgx.Row) (*RefreshToken, error) {
	t := &RefreshToken{}
	err := row.Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.DeviceID,
		&t.ExpiresAt, &t.RevokedAt, &t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *postgresTokenRepo) Create(ctx context.Context, params CreateTokenParams) (*RefreshToken, error) {
	q := `
		INSERT INTO refresh_tokens (user_id, token_hash, device_id, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + tokenColumns

	t, err := scanToken(r.db.QueryRow(ctx, q,
		params.UserID, params.TokenHash, params.DeviceID, params.ExpiresAt,
	))
	if err != nil {
		return nil, fmt.Errorf("token repo: create: %w", err)
	}
	return t, nil
}

func (r *postgresTokenRepo) GetByHash(ctx context.Context, hash string) (*RefreshToken, error) {
	q := `SELECT ` + tokenColumns + ` FROM refresh_tokens WHERE token_hash = $1`

	t, err := scanToken(r.db.QueryRow(ctx, q, hash))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("token repo: get by hash: %w", err)
	}
	return t, nil
}

func (r *postgresTokenRepo) Revoke(ctx context.Context, id uuid.UUID) error {
	q := `UPDATE refresh_tokens SET revoked_at = now() WHERE id = $1 AND revoked_at IS NULL`
	if _, err := r.db.Exec(ctx, q, id); err != nil {
		return fmt.Errorf("token repo: revoke: %w", err)
	}
	return nil
}

func (r *postgresTokenRepo) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	q := `UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`
	if _, err := r.db.Exec(ctx, q, userID); err != nil {
		return fmt.Errorf("token repo: revoke all for user: %w", err)
	}
	return nil
}

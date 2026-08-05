package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionRepository defines data operations on device_sessions.
type SessionRepository interface {
	Create(ctx context.Context, params CreateSessionParams) (*DeviceSession, error)
	TouchLastSeen(ctx context.Context, id uuid.UUID) error
}

// CreateSessionParams holds fields for a new device session.
type CreateSessionParams struct {
	UserID    uuid.UUID
	Platform  *string
	UserAgent *string
	IPAddress *string
}

// ─── PostgreSQL implementation ────────────────────────────────────────────────

type postgresSessionRepo struct {
	db *pgxpool.Pool
}

// NewSessionRepository returns a PostgreSQL-backed SessionRepository.
func NewSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &postgresSessionRepo{db: db}
}

const sessionColumns = `id, user_id, platform, user_agent, ip_address, last_seen_at, created_at`

func scanSession(row pgx.Row) (*DeviceSession, error) {
	s := &DeviceSession{}
	err := row.Scan(
		&s.ID, &s.UserID, &s.Platform, &s.UserAgent,
		&s.IPAddress, &s.LastSeenAt, &s.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *postgresSessionRepo) Create(ctx context.Context, params CreateSessionParams) (*DeviceSession, error) {
	q := `
		INSERT INTO device_sessions (user_id, platform, user_agent, ip_address)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + sessionColumns

	s, err := scanSession(r.db.QueryRow(ctx, q,
		params.UserID, params.Platform, params.UserAgent, params.IPAddress,
	))
	if err != nil {
		return nil, fmt.Errorf("session repo: create: %w", err)
	}
	return s, nil
}

func (r *postgresSessionRepo) TouchLastSeen(ctx context.Context, id uuid.UUID) error {
	q := `UPDATE device_sessions SET last_seen_at = now() WHERE id = $1`
	if _, err := r.db.Exec(ctx, q, id); err != nil {
		return fmt.Errorf("session repo: touch last seen: %w", err)
	}
	return nil
}

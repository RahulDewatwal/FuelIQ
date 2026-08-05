package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository defines all data operations on the users table.
// Implement this interface with a mock to test services without a real database.
type UserRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByFirebaseUID(ctx context.Context, firebaseUID string) (*User, error)
	UpsertByFirebaseUID(ctx context.Context, params UpsertUserParams) (*User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, params UpdateProfileParams) (*User, error)
}

// UpsertUserParams are the fields set or updated on every Google login.
type UpsertUserParams struct {
	FirebaseUID  string
	Email        *string
	Name         *string
	ProfilePhoto *string
}

// UpdateProfileParams are the user-editable fields.
// A nil pointer means "keep existing value".
type UpdateProfileParams struct {
	Name  *string
	Phone *string
}

// ─── PostgreSQL implementation ────────────────────────────────────────────────

type postgresUserRepo struct {
	db *pgxpool.Pool
}

// NewUserRepository returns a PostgreSQL-backed UserRepository.
func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &postgresUserRepo{db: db}
}

const userColumns = `
	id, firebase_uid, email, name, phone, profile_photo, role, is_active, created_at, updated_at`

func scanUser(row pgx.Row) (*User, error) {
	u := &User{}
	err := row.Scan(
		&u.ID, &u.FirebaseUID, &u.Email, &u.Name,
		&u.Phone, &u.ProfilePhoto, &u.Role, &u.IsActive,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *postgresUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	q := `SELECT` + userColumns + `
		FROM users
		WHERE id = $1 AND is_active = true`

	u, err := scanUser(r.db.QueryRow(ctx, q, id))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user repo: get by id: %w", err)
	}
	return u, nil
}

func (r *postgresUserRepo) GetByFirebaseUID(ctx context.Context, firebaseUID string) (*User, error) {
	q := `SELECT` + userColumns + `
		FROM users
		WHERE firebase_uid = $1 AND is_active = true`

	u, err := scanUser(r.db.QueryRow(ctx, q, firebaseUID))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user repo: get by firebase uid: %w", err)
	}
	return u, nil
}

func (r *postgresUserRepo) UpsertByFirebaseUID(ctx context.Context, params UpsertUserParams) (*User, error) {
	// COALESCE preserves existing values when the incoming value is NULL.
	// This means a user's name/photo set by an earlier login is never
	// overwritten if Google returns empty values.
	q := `
		INSERT INTO users (firebase_uid, email, name, profile_photo)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (firebase_uid) DO UPDATE SET
		    email         = COALESCE(EXCLUDED.email,         users.email),
		    name          = COALESCE(EXCLUDED.name,          users.name),
		    profile_photo = COALESCE(EXCLUDED.profile_photo, users.profile_photo),
		    updated_at    = now()
		RETURNING` + userColumns

	u, err := scanUser(r.db.QueryRow(ctx, q,
		params.FirebaseUID, params.Email, params.Name, params.ProfilePhoto,
	))
	if err != nil {
		return nil, fmt.Errorf("user repo: upsert: %w", err)
	}
	return u, nil
}

func (r *postgresUserRepo) UpdateProfile(ctx context.Context, id uuid.UUID, params UpdateProfileParams) (*User, error) {
	// Build query dynamically to avoid overwriting unset fields with NULL.
	setClauses := []string{"updated_at = now()"}
	args := []any{id}
	argIdx := 2

	if params.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *params.Name)
		argIdx++
	}
	if params.Phone != nil {
		setClauses = append(setClauses, fmt.Sprintf("phone = $%d", argIdx))
		args = append(args, *params.Phone)
		argIdx++
	}

	q := `UPDATE users SET ` + strings.Join(setClauses, ", ") + `
		WHERE id = $1 AND is_active = true
		RETURNING` + userColumns

	u, err := scanUser(r.db.QueryRow(ctx, q, args...))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("user repo: update profile: %w", err)
	}
	return u, nil
}

package station

import (
	"context"

	"github.com/google/uuid"
)

// StationRepository defines all database operations for the station domain.
// The interface is implemented by PostgresStationRepository (using pgx/sqlc)
// and by a mock struct in tests.
type StationRepository interface {
	// GetByID returns a single active station by UUID.
	// Returns ErrNotFound when the station does not exist or is soft-deleted.
	GetByID(ctx context.Context, id uuid.UUID) (*Station, error)

	// List returns a paginated, filtered list of active stations.
	List(ctx context.Context, q ListQuery) ([]Station, int64, error)

	// Nearby returns stations within the given radius, ordered by distance ASC.
	// Distance is computed by PostGIS and attached to each NearbyStation.
	Nearby(ctx context.Context, q NearbyQuery) ([]NearbyStation, error)

	// Search performs a case-insensitive text search on name, address, and city.
	Search(ctx context.Context, q SearchQuery) ([]Station, int64, error)

	// Create inserts a new station and returns the persisted record.
	Create(ctx context.Context, input CreateStationInput) (*Station, error)

	// Update applies partial updates and returns the updated station.
	// Returns ErrNotFound if the station does not exist or is inactive.
	Update(ctx context.Context, id uuid.UUID, input UpdateStationInput) (*Station, error)

	// Delete soft-deletes a station (sets is_active = false).
	Delete(ctx context.Context, id uuid.UUID) error

	// GetOperatorBySlug resolves an operator slug to its database record.
	// Returns ErrNotFound for unknown slugs.
	GetOperatorBySlug(ctx context.Context, slug string) (*Operator, error)

	// ExistsNearby returns true when an active station with the same name
	// is within radiusM metres of the given coordinates.
	// Used for duplicate detection before Create.
	ExistsNearby(ctx context.Context, name string, lat, lon, radiusM float64) (bool, error)
}

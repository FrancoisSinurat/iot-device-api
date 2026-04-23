package repository

import (
	"context"
	"database/sql"
	"iot-device-api/internal/domain"
	"iot-device-api/pkg/errs"

	"github.com/google/uuid"
)

// LocationRepository defines data-access operations for locations.
type LocationRepository interface {
	FindAll(ctx context.Context) ([]domain.Location, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Location, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Location, error)
	Create(ctx context.Context, loc *domain.Location) error
	Update(ctx context.Context, loc *domain.Location) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type locationRepo struct {
	db *sql.DB
}

func NewLocationRepository(db *sql.DB) LocationRepository {
	return &locationRepo{db: db}
}

func (r *locationRepo) FindAll(ctx context.Context) ([]domain.Location, error) {
	const q = `SELECT id, name, created_at FROM locations ORDER BY name`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locs []domain.Location
	for rows.Next() {
		var l domain.Location
		if err := rows.Scan(&l.ID, &l.Name, &l.CreatedAt); err != nil {
			return nil, err
		}
		locs = append(locs, l)
	}
	return locs, rows.Err()
}

func (r *locationRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Location, error) {
	const q = `SELECT id, name, created_at FROM locations WHERE id = $1`

	var l domain.Location
	err := r.db.QueryRowContext(ctx, q, id).Scan(&l.ID, &l.Name, &l.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *locationRepo) FindByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Location, error) {
	const q = `
		SELECT l.id, l.name, l.created_at
		FROM locations l
		INNER JOIN user_locations ul ON ul.location_id = l.id
		WHERE ul.user_id = $1
		ORDER BY l.name`

	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locs []domain.Location
	for rows.Next() {
		var l domain.Location
		if err := rows.Scan(&l.ID, &l.Name, &l.CreatedAt); err != nil {
			return nil, err
		}
		locs = append(locs, l)
	}
	return locs, rows.Err()
}

func (r *locationRepo) Create(ctx context.Context, loc *domain.Location) error {
	const q = `
		INSERT INTO locations (id, name, created_at)
		VALUES ($1, $2, NOW())
		RETURNING created_at`

	return r.db.QueryRowContext(ctx, q, loc.ID, loc.Name).Scan(&loc.CreatedAt)
}

func (r *locationRepo) Update(ctx context.Context, loc *domain.Location) error {
	const q = `UPDATE locations SET name = $1 WHERE id = $2`

	res, err := r.db.ExecContext(ctx, q, loc.Name, loc.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *locationRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM locations WHERE id = $1`

	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errs.ErrNotFound
	}
	return nil
}

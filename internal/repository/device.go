package repository

import (
	"context"
	"database/sql"
	"fmt"
	"iot-device-api/internal/domain"
	"iot-device-api/pkg/errs"
	"strings"

	"github.com/google/uuid"
)

// DeviceRepository defines data-access operations for devices.
type DeviceRepository interface {
	FindAll(ctx context.Context, filter domain.DeviceFilter) ([]domain.Device, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Device, error)
	Create(ctx context.Context, device *domain.Device) error
	Update(ctx context.Context, device *domain.Device) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type deviceRepo struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) DeviceRepository {
	return &deviceRepo{db: db}
}

func (r *deviceRepo) FindAll(ctx context.Context, filter domain.DeviceFilter) ([]domain.Device, error) {
	args := []interface{}{}
	conds := []string{}
	idx := 1

	if len(filter.LocationIDs) > 0 {
		placeholders := make([]string, len(filter.LocationIDs))
		for i, id := range filter.LocationIDs {
			placeholders[i] = fmt.Sprintf("$%d", idx)
			args = append(args, id)
			idx++
		}
		conds = append(conds, fmt.Sprintf("d.location_id IN (%s)", strings.Join(placeholders, ",")))
	}

	if filter.Status != "" {
		conds = append(conds, fmt.Sprintf("d.status = $%d", idx))
		args = append(args, filter.Status)
		idx++
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	q := fmt.Sprintf(`
		SELECT d.id, d.name, d.location_id, d.status, d.created_at, d.updated_at,
		       l.id, l.name, l.created_at
		FROM devices d
		INNER JOIN locations l ON l.id = d.location_id
		%s
		ORDER BY d.name`, where)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var d domain.Device
		var loc domain.Location
		if err := rows.Scan(
			&d.ID, &d.Name, &d.LocationID, &d.Status, &d.CreatedAt, &d.UpdatedAt,
			&loc.ID, &loc.Name, &loc.CreatedAt,
		); err != nil {
			return nil, err
		}
		d.Location = &loc
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *deviceRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Device, error) {
	const q = `
		SELECT d.id, d.name, d.location_id, d.status, d.created_at, d.updated_at,
		       l.id, l.name, l.created_at
		FROM devices d
		INNER JOIN locations l ON l.id = d.location_id
		WHERE d.id = $1`

	var d domain.Device
	var loc domain.Location
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&d.ID, &d.Name, &d.LocationID, &d.Status, &d.CreatedAt, &d.UpdatedAt,
		&loc.ID, &loc.Name, &loc.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	d.Location = &loc
	return &d, nil
}

func (r *deviceRepo) Create(ctx context.Context, device *domain.Device) error {
	const q = `
		INSERT INTO devices (id, name, location_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING created_at, updated_at`

	return r.db.QueryRowContext(ctx, q,
		device.ID, device.Name, device.LocationID, device.Status,
	).Scan(&device.CreatedAt, &device.UpdatedAt)
}

func (r *deviceRepo) Update(ctx context.Context, device *domain.Device) error {
	const q = `
		UPDATE devices
		SET name = $1, location_id = $2, status = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at`

	err := r.db.QueryRowContext(ctx, q,
		device.Name, device.LocationID, device.Status, device.ID,
	).Scan(&device.UpdatedAt)
	if err == sql.ErrNoRows {
		return errs.ErrNotFound
	}
	return err
}

func (r *deviceRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM devices WHERE id = $1`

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

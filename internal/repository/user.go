package repository

import (
	"context"
	"database/sql"
	"iot-device-api/internal/domain"
	"iot-device-api/pkg/errs"

	"github.com/google/uuid"
)

// UserRepository defines data-access operations for users.
type UserRepository interface {
	FindAll(ctx context.Context) ([]domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error

	// location access management
	SetLocationAccess(ctx context.Context, userID uuid.UUID, locationIDs []uuid.UUID) error
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) FindAll(ctx context.Context) ([]domain.User, error) {
	const q = `
		SELECT id, name, email, role, created_at, updated_at
		FROM users
		ORDER BY name`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// attach location access for each user
	for i := range users {
		locs, err := r.findLocationsByUserID(ctx, users[i].ID)
		if err != nil {
			return nil, err
		}
		users[i].Locations = locs
	}
	return users, nil
}

func (r *userRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const q = `
		SELECT id, name, email, password, role, created_at, updated_at
		FROM users WHERE id = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	locs, err := r.findLocationsByUserID(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	u.Locations = locs
	return &u, nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, name, email, password, role, created_at, updated_at
		FROM users WHERE email = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, q, email).
		Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	locs, err := r.findLocationsByUserID(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	u.Locations = locs
	return &u, nil
}

func (r *userRepo) Create(ctx context.Context, user *domain.User) error {
	const q = `
		INSERT INTO users (id, name, email, password, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING created_at, updated_at`

	return r.db.QueryRowContext(ctx, q,
		user.ID, user.Name, user.Email, user.Password, user.Role,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepo) Update(ctx context.Context, user *domain.User) error {
	const q = `
		UPDATE users
		SET name = $1, email = $2, password = $3, role = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at`

	err := r.db.QueryRowContext(ctx, q,
		user.Name, user.Email, user.Password, user.Role, user.ID,
	).Scan(&user.UpdatedAt)
	if err == sql.ErrNoRows {
		return errs.ErrNotFound
	}
	return err
}

func (r *userRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM users WHERE id = $1`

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

// SetLocationAccess replaces all location assignments for a user atomically.
func (r *userRepo) SetLocationAccess(ctx context.Context, userID uuid.UUID, locationIDs []uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.ExecContext(ctx, `DELETE FROM user_locations WHERE user_id = $1`, userID); err != nil {
		return err
	}

	for _, locID := range locationIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO user_locations (user_id, location_id) VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`,
			userID, locID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *userRepo) findLocationsByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Location, error) {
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

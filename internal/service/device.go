package service

import (
	"context"
	"iot-device-api/internal/domain"
	"iot-device-api/internal/dto/request"
	"iot-device-api/internal/repository"
	"iot-device-api/pkg/errs"

	"github.com/google/uuid"
)

// DeviceService handles device management business logic.
type DeviceService interface {
	GetAll(ctx context.Context, userID uuid.UUID, isAdmin bool, statusFilter string) ([]domain.Device, error)
	GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID, isAdmin bool) (*domain.Device, error)
	Create(ctx context.Context, req request.CreateDevice, userID uuid.UUID, isAdmin bool) (*domain.Device, error)
	Update(ctx context.Context, id uuid.UUID, req request.UpdateDevice, userID uuid.UUID, isAdmin bool) (*domain.Device, error)
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, isAdmin bool) error
}

type deviceService struct {
	deviceRepo   repository.DeviceRepository
	locationRepo repository.LocationRepository
	userRepo     repository.UserRepository
}

func NewDeviceService(
	deviceRepo repository.DeviceRepository,
	locationRepo repository.LocationRepository,
	userRepo repository.UserRepository,
) DeviceService {
	return &deviceService{
		deviceRepo:   deviceRepo,
		locationRepo: locationRepo,
		userRepo:     userRepo,
	}
}

// GetAll returns devices visible to the caller.
// Admins see everything; staff see only devices in their assigned locations.
func (s *deviceService) GetAll(ctx context.Context, userID uuid.UUID, isAdmin bool, statusFilter string) ([]domain.Device, error) {
	filter := domain.DeviceFilter{Status: statusFilter}

	if !isAdmin {
		locs, err := s.locationRepo.FindByUserID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if len(locs) == 0 {
			return []domain.Device{}, nil
		}
		for _, l := range locs {
			filter.LocationIDs = append(filter.LocationIDs, l.ID)
		}
	}

	return s.deviceRepo.FindAll(ctx, filter)
}

// GetByID returns a single device, enforcing location access for staff.
func (s *deviceService) GetByID(ctx context.Context, id uuid.UUID, userID uuid.UUID, isAdmin bool) (*domain.Device, error) {
	device, err := s.deviceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !isAdmin {
		if err := s.assertLocationAccess(ctx, userID, device.LocationID); err != nil {
			return nil, err
		}
	}
	return device, nil
}

// Create adds a new device.
// Staff may only create devices in locations they have access to.
func (s *deviceService) Create(ctx context.Context, req request.CreateDevice, userID uuid.UUID, isAdmin bool) (*domain.Device, error) {
	if _, err := s.locationRepo.FindByID(ctx, req.LocationID); err != nil {
		return nil, errs.New(400, "location not found")
	}

	if !isAdmin {
		if err := s.assertLocationAccess(ctx, userID, req.LocationID); err != nil {
			return nil, err
		}
	}

	device := &domain.Device{
		ID:         uuid.New(),
		Name:       req.Name,
		LocationID: req.LocationID,
		Status:     req.Status,
	}

	if err := s.deviceRepo.Create(ctx, device); err != nil {
		return nil, err
	}

	return s.deviceRepo.FindByID(ctx, device.ID)
}

// Update modifies an existing device.
func (s *deviceService) Update(ctx context.Context, id uuid.UUID, req request.UpdateDevice, userID uuid.UUID, isAdmin bool) (*domain.Device, error) {
	device, err := s.deviceRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !isAdmin {
		if err := s.assertLocationAccess(ctx, userID, device.LocationID); err != nil {
			return nil, err
		}
	}

	if req.Name != "" {
		device.Name = req.Name
	}
	if req.Status != "" {
		device.Status = req.Status
	}
	if req.LocationID != uuid.Nil {
		if _, err := s.locationRepo.FindByID(ctx, req.LocationID); err != nil {
			return nil, errs.New(400, "location not found")
		}
		if !isAdmin {
			if err := s.assertLocationAccess(ctx, userID, req.LocationID); err != nil {
				return nil, err
			}
		}
		device.LocationID = req.LocationID
	}

	if err := s.deviceRepo.Update(ctx, device); err != nil {
		return nil, err
	}

	return s.deviceRepo.FindByID(ctx, device.ID)
}

// Delete removes a device.
func (s *deviceService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, isAdmin bool) error {
	device, err := s.deviceRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !isAdmin {
		if err := s.assertLocationAccess(ctx, userID, device.LocationID); err != nil {
			return err
		}
	}

	return s.deviceRepo.Delete(ctx, id)
}

// assertLocationAccess returns ErrForbidden if the user has no access to the location.
func (s *deviceService) assertLocationAccess(ctx context.Context, userID, locationID uuid.UUID) error {
	locs, err := s.locationRepo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}
	for _, l := range locs {
		if l.ID == locationID {
			return nil
		}
	}
	return errs.ErrForbidden
}

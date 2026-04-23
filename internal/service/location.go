package service

import (
	"context"
	"iot-device-api/internal/domain"
	"iot-device-api/internal/dto/request"
	"iot-device-api/internal/repository"

	"github.com/google/uuid"
)

// LocationService handles location management business logic.
type LocationService interface {
	GetAll(ctx context.Context) ([]domain.Location, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Location, error)
	Create(ctx context.Context, req request.CreateLocation) (*domain.Location, error)
	Update(ctx context.Context, id uuid.UUID, req request.UpdateLocation) (*domain.Location, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type locationService struct {
	locationRepo repository.LocationRepository
}

func NewLocationService(locationRepo repository.LocationRepository) LocationService {
	return &locationService{locationRepo: locationRepo}
}

func (s *locationService) GetAll(ctx context.Context) ([]domain.Location, error) {
	return s.locationRepo.FindAll(ctx)
}

func (s *locationService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Location, error) {
	return s.locationRepo.FindByID(ctx, id)
}

func (s *locationService) Create(ctx context.Context, req request.CreateLocation) (*domain.Location, error) {
	loc := &domain.Location{
		ID:   uuid.New(),
		Name: req.Name,
	}
	if err := s.locationRepo.Create(ctx, loc); err != nil {
		return nil, err
	}
	return loc, nil
}

func (s *locationService) Update(ctx context.Context, id uuid.UUID, req request.UpdateLocation) (*domain.Location, error) {
	loc, err := s.locationRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	loc.Name = req.Name
	if err := s.locationRepo.Update(ctx, loc); err != nil {
		return nil, err
	}
	return loc, nil
}

func (s *locationService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.locationRepo.Delete(ctx, id)
}

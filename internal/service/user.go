package service

import (
	"context"
	"iot-device-api/internal/domain"
	"iot-device-api/internal/dto/request"
	"iot-device-api/internal/repository"
	"iot-device-api/pkg/errs"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService handles user management business logic.
type UserService interface {
	GetAll(ctx context.Context) ([]domain.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	Create(ctx context.Context, req request.CreateUser) (*domain.User, error)
	Update(ctx context.Context, id uuid.UUID, req request.UpdateUser) (*domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type userService struct {
	userRepo     repository.UserRepository
	locationRepo repository.LocationRepository
}

func NewUserService(userRepo repository.UserRepository, locationRepo repository.LocationRepository) UserService {
	return &userService{userRepo: userRepo, locationRepo: locationRepo}
}

func (s *userService) GetAll(ctx context.Context) ([]domain.User, error) {
	return s.userRepo.FindAll(ctx)
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.userRepo.FindByID(ctx, id)
}

func (s *userService) Create(ctx context.Context, req request.CreateUser) (*domain.User, error) {
	// ensure no duplicate email
	if existing, _ := s.userRepo.FindByEmail(ctx, req.Email); existing != nil {
		return nil, errs.ErrConflict
	}

	// validate all location IDs exist
	for _, locID := range req.LocationIDs {
		if _, err := s.locationRepo.FindByID(ctx, locID); err != nil {
			return nil, errs.New(400, "location "+locID.String()+" not found")
		}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errs.ErrInternal
	}

	user := &domain.User{
		ID:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashed),
		Role:     req.Role,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	if err := s.userRepo.SetLocationAccess(ctx, user.ID, req.LocationIDs); err != nil {
		return nil, err
	}

	// reload to get the location objects attached
	return s.userRepo.FindByID(ctx, user.ID)
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, req request.UpdateUser) (*domain.User, error) {
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Role != "" {
		user.Role = req.Role
	}
	if req.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, errs.ErrInternal
		}
		user.Password = string(hashed)
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	if len(req.LocationIDs) > 0 {
		// validate locations
		for _, locID := range req.LocationIDs {
			if _, err := s.locationRepo.FindByID(ctx, locID); err != nil {
				return nil, errs.New(400, "location "+locID.String()+" not found")
			}
		}
		if err := s.userRepo.SetLocationAccess(ctx, id, req.LocationIDs); err != nil {
			return nil, err
		}
	}

	return s.userRepo.FindByID(ctx, id)
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.userRepo.Delete(ctx, id)
}

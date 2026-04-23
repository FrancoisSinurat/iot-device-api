package service

import (
	"context"
	"iot-device-api/internal/config"
	"iot-device-api/internal/dto/request"
	dtoresponse "iot-device-api/internal/dto/response"
	"iot-device-api/internal/repository"
	"iot-device-api/pkg/errs"
	pkgjwt "iot-device-api/pkg/jwt"

	"golang.org/x/crypto/bcrypt"
)

// AuthService handles authentication business logic.
type AuthService interface {
	Login(ctx context.Context, req request.Login) (*dtoresponse.Login, error)
}

type authService struct {
	userRepo repository.UserRepository
	cfg      config.JWTConfig
}

func NewAuthService(userRepo repository.UserRepository, cfg config.JWTConfig) AuthService {
	return &authService{userRepo: userRepo, cfg: cfg}
}

func (s *authService) Login(ctx context.Context, req request.Login) (*dtoresponse.Login, error) {
	user, err := s.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		// return generic error to avoid email enumeration
		return nil, errs.New(401, "invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errs.New(401, "invalid email or password")
	}

	token, err := pkgjwt.Generate(user.ID, user.Email, user.Role, s.cfg.Secret, s.cfg.Expiry)
	if err != nil {
		return nil, errs.ErrInternal
	}

	// clear sensitive field before returning
	user.Password = ""

	result := dtoresponse.NewLogin(token, *user)
	return &result, nil
}

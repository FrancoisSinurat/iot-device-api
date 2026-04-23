package handler

import (
	"iot-device-api/internal/dto/request"
	dtoresponse "iot-device-api/internal/dto/response"
	"iot-device-api/internal/middleware"
	"iot-device-api/internal/service"
	"iot-device-api/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	authSvc  service.AuthService
	userSvc  service.UserService
	validate *validator.Validate
}

func NewAuthHandler(authSvc service.AuthService, userSvc service.UserService, validate *validator.Validate) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, userSvc: userSvc, validate: validate}
}

// Login godoc
// @Summary      Login
// @Description  Authenticate with email and password, receive a JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body request.Login true "Login credentials"
// @Success      200  {object}  response.Envelope{data=dtoresponse.Login}
// @Failure      400  {object}  response.Envelope
// @Failure      401  {object}  response.Envelope
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req request.Login
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}

	result, err := h.authSvc.Login(c.Context(), req)
	if err != nil {
		return response.Fail(c, err)
	}

	return response.OK(c, "login successful", result)
}

// Me godoc
// @Summary      Get current user
// @Description  Returns the profile of the authenticated user
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Envelope{data=dtoresponse.User}
// @Failure      401  {object}  response.Envelope
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	claims := middleware.GetClaims(c)

	user, err := h.userSvc.GetByID(c.Context(), claims.UserID)
	if err != nil {
		return response.Fail(c, err)
	}

	return response.OK(c, "user retrieved", dtoresponse.NewUser(*user))
}

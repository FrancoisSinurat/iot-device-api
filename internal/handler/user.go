package handler

import (
	"iot-device-api/internal/dto/request"
	dtoresponse "iot-device-api/internal/dto/response"
	"iot-device-api/internal/service"
	"iot-device-api/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// UserHandler handles user CRUD endpoints (admin only).
type UserHandler struct {
	userSvc  service.UserService
	validate *validator.Validate
}

func NewUserHandler(userSvc service.UserService, validate *validator.Validate) *UserHandler {
	return &UserHandler{userSvc: userSvc, validate: validate}
}

// List godoc
// @Summary      List users
// @Description  Returns all users (admin only)
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Envelope{data=[]dtoresponse.User}
// @Failure      401  {object}  response.Envelope
// @Failure      403  {object}  response.Envelope
// @Router       /users [get]
func (h *UserHandler) List(c *fiber.Ctx) error {
	users, err := h.userSvc.GetAll(c.Context())
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "users retrieved", dtoresponse.NewUsers(users))
}

// Get godoc
// @Summary      Get user
// @Description  Returns a single user by ID (admin only)
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "User ID"
// @Success      200  {object}  response.Envelope{data=dtoresponse.User}
// @Failure      404  {object}  response.Envelope
// @Router       /users/{id} [get]
func (h *UserHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid user id")
	}

	user, err := h.userSvc.GetByID(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "user retrieved", dtoresponse.NewUser(*user))
}

// Create godoc
// @Summary      Create user
// @Description  Creates a new user (admin only)
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body request.CreateUser true "User data"
// @Success      201  {object}  response.Envelope{data=dtoresponse.User}
// @Failure      400  {object}  response.Envelope
// @Failure      409  {object}  response.Envelope
// @Router       /users [post]
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req request.CreateUser
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}

	user, err := h.userSvc.Create(c.Context(), req)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.Created(c, "user created", dtoresponse.NewUser(*user))
}

// Update godoc
// @Summary      Update user
// @Description  Updates an existing user (admin only)
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "User ID"
// @Param        body body request.UpdateUser true "User update data"
// @Success      200  {object}  response.Envelope{data=dtoresponse.User}
// @Failure      404  {object}  response.Envelope
// @Router       /users/{id} [put]
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req request.UpdateUser
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}

	user, err := h.userSvc.Update(c.Context(), id, req)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "user updated", dtoresponse.NewUser(*user))
}

// Delete godoc
// @Summary      Delete user
// @Description  Deletes a user (admin only)
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  string  true  "User ID"
// @Success      204
// @Failure      404  {object}  response.Envelope
// @Router       /users/{id} [delete]
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.userSvc.Delete(c.Context(), id); err != nil {
		return response.Fail(c, err)
	}
	return response.NoContent(c)
}

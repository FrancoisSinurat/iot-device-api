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

// LocationHandler handles location CRUD endpoints (admin only).
type LocationHandler struct {
	locationSvc service.LocationService
	validate    *validator.Validate
}

func NewLocationHandler(locationSvc service.LocationService, validate *validator.Validate) *LocationHandler {
	return &LocationHandler{locationSvc: locationSvc, validate: validate}
}

// List godoc
// @Summary      List locations
// @Description  Returns all locations
// @Tags         locations
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Envelope{data=[]dtoresponse.Location}
// @Router       /locations [get]
func (h *LocationHandler) List(c *fiber.Ctx) error {
	locs, err := h.locationSvc.GetAll(c.Context())
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "locations retrieved", dtoresponse.NewLocations(locs))
}

// Get godoc
// @Summary      Get location
// @Description  Returns a single location by ID
// @Tags         locations
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  string  true  "Location ID"
// @Success      200  {object}  response.Envelope{data=dtoresponse.Location}
// @Failure      404  {object}  response.Envelope
// @Router       /locations/{id} [get]
func (h *LocationHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid location id")
	}
	loc, err := h.locationSvc.GetByID(c.Context(), id)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "location retrieved", dtoresponse.NewLocation(*loc))
}

// Create godoc
// @Summary      Create location
// @Description  Creates a new location (admin only)
// @Tags         locations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body request.CreateLocation true "Location data"
// @Success      201  {object}  response.Envelope{data=dtoresponse.Location}
// @Router       /locations [post]
func (h *LocationHandler) Create(c *fiber.Ctx) error {
	var req request.CreateLocation
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}
	loc, err := h.locationSvc.Create(c.Context(), req)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.Created(c, "location created", dtoresponse.NewLocation(*loc))
}

// Update godoc
// @Summary      Update location
// @Description  Updates an existing location (admin only)
// @Tags         locations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Location ID"
// @Param        body body request.UpdateLocation true "Location update"
// @Success      200  {object}  response.Envelope{data=dtoresponse.Location}
// @Router       /locations/{id} [put]
func (h *LocationHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid location id")
	}
	var req request.UpdateLocation
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}
	loc, err := h.locationSvc.Update(c.Context(), id, req)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "location updated", dtoresponse.NewLocation(*loc))
}

// Delete godoc
// @Summary      Delete location
// @Description  Deletes a location (admin only)
// @Tags         locations
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  string  true  "Location ID"
// @Success      204
// @Failure      404  {object}  response.Envelope
// @Router       /locations/{id} [delete]
func (h *LocationHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid location id")
	}
	if err := h.locationSvc.Delete(c.Context(), id); err != nil {
		return response.Fail(c, err)
	}
	return response.NoContent(c)
}

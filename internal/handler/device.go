package handler

import (
	"iot-device-api/internal/domain"
	"iot-device-api/internal/dto/request"
	dtoresponse "iot-device-api/internal/dto/response"
	"iot-device-api/internal/middleware"
	"iot-device-api/internal/service"
	"iot-device-api/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// DeviceHandler handles device CRUD endpoints.
type DeviceHandler struct {
	deviceSvc service.DeviceService
	validate  *validator.Validate
}

func NewDeviceHandler(deviceSvc service.DeviceService, validate *validator.Validate) *DeviceHandler {
	return &DeviceHandler{deviceSvc: deviceSvc, validate: validate}
}

// List godoc
// @Summary      List devices
// @Description  Returns devices visible to the current user (filtered by location access)
// @Tags         devices
// @Produce      json
// @Security     BearerAuth
// @Param        status  query  string  false  "Filter by status (online|offline)"
// @Success      200  {object}  response.Envelope{data=[]dtoresponse.Device}
// @Failure      401  {object}  response.Envelope
// @Router       /devices [get]
func (h *DeviceHandler) List(c *fiber.Ctx) error {
	claims := middleware.GetClaims(c)
	status := c.Query("status")

	devices, err := h.deviceSvc.GetAll(c.Context(), claims.UserID, claims.Role == domain.RoleAdmin, status)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "devices retrieved", dtoresponse.NewDevices(devices))
}

// Get godoc
// @Summary      Get device
// @Description  Returns a single device by ID (access-controlled)
// @Tags         devices
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  string  true  "Device ID"
// @Success      200  {object}  response.Envelope{data=dtoresponse.Device}
// @Failure      403  {object}  response.Envelope
// @Failure      404  {object}  response.Envelope
// @Router       /devices/{id} [get]
func (h *DeviceHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid device id")
	}

	claims := middleware.GetClaims(c)
	device, err := h.deviceSvc.GetByID(c.Context(), id, claims.UserID, claims.Role == domain.RoleAdmin)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "device retrieved", dtoresponse.NewDevice(*device))
}

// Create godoc
// @Summary      Create device
// @Description  Creates a new device (staff can only create in their assigned locations)
// @Tags         devices
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body request.CreateDevice true "Device data"
// @Success      201  {object}  response.Envelope{data=dtoresponse.Device}
// @Failure      400  {object}  response.Envelope
// @Failure      403  {object}  response.Envelope
// @Router       /devices [post]
func (h *DeviceHandler) Create(c *fiber.Ctx) error {
	var req request.CreateDevice
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}

	claims := middleware.GetClaims(c)
	device, err := h.deviceSvc.Create(c.Context(), req, claims.UserID, claims.Role == domain.RoleAdmin)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.Created(c, "device created", dtoresponse.NewDevice(*device))
}

// Update godoc
// @Summary      Update device
// @Description  Updates an existing device
// @Tags         devices
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path  string  true  "Device ID"
// @Param        body body request.UpdateDevice true "Device update data"
// @Success      200  {object}  response.Envelope{data=dtoresponse.Device}
// @Failure      400  {object}  response.Envelope
// @Failure      403  {object}  response.Envelope
// @Failure      404  {object}  response.Envelope
// @Router       /devices/{id} [put]
func (h *DeviceHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid device id")
	}

	var req request.UpdateDevice
	if err := c.BodyParser(&req); err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return response.FailMsg(c, fiber.StatusUnprocessableEntity, formatValidationErrors(err))
	}

	claims := middleware.GetClaims(c)
	device, err := h.deviceSvc.Update(c.Context(), id, req, claims.UserID, claims.Role == domain.RoleAdmin)
	if err != nil {
		return response.Fail(c, err)
	}
	return response.OK(c, "device updated", dtoresponse.NewDevice(*device))
}

// Delete godoc
// @Summary      Delete device
// @Description  Deletes a device
// @Tags         devices
// @Produce      json
// @Security     BearerAuth
// @Param        id  path  string  true  "Device ID"
// @Success      204
// @Failure      403  {object}  response.Envelope
// @Failure      404  {object}  response.Envelope
// @Router       /devices/{id} [delete]
func (h *DeviceHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.FailMsg(c, fiber.StatusBadRequest, "invalid device id")
	}

	claims := middleware.GetClaims(c)
	if err := h.deviceSvc.Delete(c.Context(), id, claims.UserID, claims.Role == domain.RoleAdmin); err != nil {
		return response.Fail(c, err)
	}
	return response.NoContent(c)
}

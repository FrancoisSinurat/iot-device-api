package response

import (
	"iot-device-api/pkg/errs"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// Envelope is the standard API response wrapper.
type Envelope struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func OK(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusOK).JSON(Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(http.StatusCreated).JSON(Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(http.StatusNoContent)
}

// Fail writes an error response. Accepts *errs.AppError or plain error.
func Fail(c *fiber.Ctx, err error) error {
	var appErr *errs.AppError
	var ok bool
	if appErr, ok = err.(*errs.AppError); !ok {
		appErr = errs.ErrInternal
	}
	return c.Status(appErr.Code).JSON(Envelope{
		Success: false,
		Error:   appErr.Message,
	})
}

// FailMsg writes a custom error message with a specific status.
func FailMsg(c *fiber.Ctx, statusCode int, message string) error {
	return c.Status(statusCode).JSON(Envelope{
		Success: false,
		Error:   message,
	})
}

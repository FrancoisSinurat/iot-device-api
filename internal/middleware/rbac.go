package middleware

import (
	"iot-device-api/pkg/errs"
	"iot-device-api/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// RequireRole returns a middleware that allows only the specified roles.
// Must be placed after the JWT middleware.
func RequireRole(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if _, ok := allowed[claims.Role]; !ok {
			return response.Fail(c, errs.ErrForbidden)
		}
		return c.Next()
	}
}

package middleware

import (
	"iot-device-api/pkg/errs"
	pkgjwt "iot-device-api/pkg/jwt"
	"iot-device-api/pkg/response"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const claimsKey = "claims"

// JWT returns a middleware that validates the Bearer token and stores claims in context.
func JWT(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return response.Fail(c, errs.ErrUnauthorized)
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			return response.Fail(c, errs.ErrUnauthorized)
		}

		claims, err := pkgjwt.Parse(parts[1], secret)
		if err != nil {
			return response.Fail(c, errs.ErrUnauthorized)
		}

		c.Locals(claimsKey, claims)
		return c.Next()
	}
}

// GetClaims retrieves JWT claims stored by the JWT middleware.
func GetClaims(c *fiber.Ctx) *pkgjwt.Claims {
	return c.Locals(claimsKey).(*pkgjwt.Claims)
}

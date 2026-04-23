package middleware

import (
	pkgjwt "iot-device-api/pkg/jwt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// RequestLogger returns a middleware that logs each HTTP request with zap.
//
// Important: c.Response().StatusCode() is read BEFORE Fiber's ErrorHandler
// runs, so it would always return 200 for unmatched routes. We detect the
// real status by inspecting the returned error when c.Next() fails.
func RequestLogger(log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)

		// Determine the actual HTTP status code.
		// When c.Next() returns a *fiber.Error the ErrorHandler hasn't run yet,
		// so c.Response().StatusCode() is still 200. We must read from the error.
		status := c.Response().StatusCode()
		if err != nil {
			if fiberErr, ok := err.(*fiber.Error); ok {
				status = fiberErr.Code
			} else {
				status = fiber.StatusInternalServerError
			}
		}

		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.Duration("latency", duration),
			zap.String("ip", c.IP()),
			zap.String("user_agent", c.Get("User-Agent")),
		}

		// attach user id when JWT claims are available
		if claims, ok := c.Locals(claimsKey).(*pkgjwt.Claims); ok && claims != nil {
			fields = append(fields, zap.String("user_id", claims.UserID.String()))
		}

		switch {
		case status >= 500:
			log.Error("request completed", fields...)
		case status >= 400:
			log.Warn("request completed", fields...)
		default:
			log.Info("request completed", fields...)
		}

		return err
	}
}

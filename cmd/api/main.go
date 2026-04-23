package main

import (
	"context"
	"database/sql"
	"fmt"
	"iot-device-api/internal/config"
	"iot-device-api/internal/handler"
	"iot-device-api/internal/repository"
	"iot-device-api/internal/routes"
	"iot-device-api/internal/service"
	"iot-device-api/pkg/database"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// ── Load env ────────────────────────────────────────────────────────────────
	_ = godotenv.Load() // tolerates missing .env in production

	cfg := config.Load()

	// ── Logger ──────────────────────────────────────────────────────────────────
	log := newLogger(cfg.App.Env)
	defer log.Sync() //nolint:errcheck

	// ── Database ─────────────────────────────────────────────────────────────────
	db, err := database.New(database.Config{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		Name:     cfg.Database.Name,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()
	log.Info("database connected", zap.String("db", cfg.Database.Name))

	// ── Run seeder on startup (dev only) ─────────────────────────────────────────
	if cfg.App.Env == "development" {
		if err := seed(db, log); err != nil {
			log.Warn("seeder encountered an error", zap.Error(err))
		}
	}

	// ── Wire dependencies ────────────────────────────────────────────────────────
	validate := validator.New()

	// repositories
	userRepo := repository.NewUserRepository(db)
	deviceRepo := repository.NewDeviceRepository(db)
	locationRepo := repository.NewLocationRepository(db)

	// services
	authSvc := service.NewAuthService(userRepo, cfg.JWT)
	userSvc := service.NewUserService(userRepo, locationRepo)
	deviceSvc := service.NewDeviceService(deviceRepo, locationRepo, userRepo)
	locationSvc := service.NewLocationService(locationRepo)

	// handlers
	handlers := routes.Handlers{
		Auth:     handler.NewAuthHandler(authSvc, userSvc, validate),
		User:     handler.NewUserHandler(userSvc, validate),
		Device:   handler.NewDeviceHandler(deviceSvc, validate),
		Location: handler.NewLocationHandler(locationSvc, validate),
	}

	// ── Fiber app ────────────────────────────────────────────────────────────────
	app := fiber.New(fiber.Config{
		AppName:      "IoT Device API v1",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorHandler: globalErrorHandler,
	})

	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	routes.Register(app, handlers, cfg.JWT.Secret, log)

	// ── Graceful shutdown ────────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		log.Info("server starting", zap.String("address", addr))
		if err := app.Listen(addr); err != nil {
			log.Error("server error", zap.Error(err))
		}
	}()

	<-quit
	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Error("shutdown error", zap.Error(err))
	}
	log.Info("server stopped")
}

func newLogger(env string) *zap.Logger {
	var cfg zap.Config
	if env == "production" {
		cfg = zap.NewProductionConfig()
	} else {
		cfg = zap.NewDevelopmentConfig()
		cfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}
	log, _ := cfg.Build()
	return log
}

func globalErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		msg = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error":   msg,
	})
}

// seed creates the default admin user and sample data if they don't exist.
func seed(db *sql.DB, log *zap.Logger) error {
	ctx := context.Background()

	// check if admin exists
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil // already seeded
	}

	log.Info("seeding default admin user and sample data...")

	// create sample locations
	_, err := db.ExecContext(ctx, `
		INSERT INTO locations (id, name) VALUES
		  ('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'Jakarta Office'),
		  ('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'Surabaya Office'),
		  ('cccccccc-cccc-cccc-cccc-cccccccccccc', 'Bandung Office')
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed locations: %w", err)
	}

	// bcrypt hash for "admin123" (cost=10)
	const adminHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, password, role) VALUES
		  ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'Admin User', 'admin@example.com', $1, 'admin')
		ON CONFLICT DO NOTHING`, adminHash)
	if err != nil {
		return fmt.Errorf("seed admin user: %w", err)
	}

	// give admin access to all locations
	_, err = db.ExecContext(ctx, `
		INSERT INTO user_locations (user_id, location_id) VALUES
		  ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'),
		  ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb'),
		  ('dddddddd-dddd-dddd-dddd-dddddddddddd', 'cccccccc-cccc-cccc-cccc-cccccccccccc')
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed user_locations: %w", err)
	}

	// sample staff user (password: staff123)
	const staffHash = "$2a$10$p9h8oMK17mZMkPYUqWM.2eepHBi8rC7GFwNSHBXAD5w3pXniPB3R2"
	_, err = db.ExecContext(ctx, `
		INSERT INTO users (id, name, email, password, role) VALUES
		  ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'Staff User', 'staff@example.com', $1, 'staff')
		ON CONFLICT DO NOTHING`, staffHash)
	if err != nil {
		return fmt.Errorf("seed staff user: %w", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO user_locations (user_id, location_id) VALUES
		  ('eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa')
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed staff user_locations: %w", err)
	}

	// sample devices
	_, err = db.ExecContext(ctx, `
		INSERT INTO devices (id, name, location_id, status) VALUES
		  ('11111111-1111-1111-1111-111111111111', 'Temperature Sensor A', 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'online'),
		  ('22222222-2222-2222-2222-222222222222', 'Door Lock B',          'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', 'offline'),
		  ('33333333-3333-3333-3333-333333333333', 'CCTV Camera 1',        'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', 'online'),
		  ('44444444-4444-4444-4444-444444444444', 'Smart Light C',        'cccccccc-cccc-cccc-cccc-cccccccccccc', 'online')
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return fmt.Errorf("seed devices: %w", err)
	}

	log.Info("seed completed successfully")
	return nil
}

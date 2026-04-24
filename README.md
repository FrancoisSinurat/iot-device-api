# IoT Device API

Backend REST API for an IoT device management dashboard — built with **Go**, **Fiber**, and **PostgreSQL** (no ORM).

---

## Tech Stack

| Layer        | Technology                              |
|--------------|-----------------------------------------|
| Language     | Go 1.21                                 |
| HTTP         | [Fiber v2](https://gofiber.io)          |
| Database     | PostgreSQL 16 (raw `database/sql` + pgx)|
| Auth         | JWT (golang-jwt/jwt v5)                 |
| Password     | bcrypt (golang.org/x/crypto)            |
| Validation   | go-playground/validator v10             |
| Logging      | Uber Zap (structured JSON logs)         |
| Containers   | Docker + Docker Compose                 |

---

## Project Structure

```
.
├── cmd/api/            → main.go (entry point, DI wiring)
├── internal/
│   ├── config/         → env-based config loader
│   ├── domain/         → core entities (user, device, location)
│   ├── dto/request/    → HTTP request payloads + validation tags
│   ├── dto/response/   → HTTP response shapes (API layer)
│   ├── handler/        → HTTP handlers (thin layer)
│   ├── middleware/     → JWT auth, RBAC, request logger
│   ├── repository/     → database access (interfaces + PostgreSQL, no ORM)
│   ├── routes/         → route registration
│   └── service/        → business logic (location isolation, bcrypt, etc.)
├── pkg/
│   ├── database/       → PostgreSQL connection pool helper
│   ├── errs/           → structured AppError type + sentinels
│   ├── jwt/            → token generation & parsing
│   └── response/       → standard JSON response helpers
├── migrations/
│   ├── 001_init.sql    → schema (tables, indexes, triggers)
│   └── 002_seed.sql    → demo data (admin + staff + devices)
├── docs/
│   ├── swagger.yaml                      → OpenAPI 3.0 (also served at GET /openapi.yaml)
│   ├── IoT_Device_API.postman_collection.json
│   └── IoT_Device_API.postman_environment.json
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── .air.toml           → Air live-reload config (local dev)
└── .env.example
```

---

## Quick Start

### Option A — Docker (recommended)

```bash
# 1. Clone & enter directory
git clone <repo-url>
cd iot-device-api

# 2. Copy env (defaults work with docker-compose)
cp .env.example .env

# 3. Start everything (PostgreSQL + API)
docker compose up --build -d

# 4. Check logs
docker compose logs -f api
```

The API will be available at **http://localhost:8080**.  
Migrations and seed data are applied automatically on the first run.

---

### Option B — Local (requires PostgreSQL running locally)

```bash
# 1. Install Go 1.21+, PostgreSQL 16

# 2. Create the database
psql -U postgres -c "CREATE DATABASE iot_devices;"

# 3. Apply schema + seed
psql -U postgres -d iot_devices -f migrations/001_init.sql
psql -U postgres -d iot_devices -f migrations/002_seed.sql

# 4. Configure environment
cp .env.example .env
# edit DB_* values as needed

# 5. Download dependencies
go mod tidy

# 6. Run
go run ./cmd/api
```

Hot reload during development (optional):

```bash
go install github.com/air-verse/air@latest
make air
# or: air
```

Air reads `.air.toml`, rebuilds on Go file changes, and runs **`./tmp/main.exe`** on all platforms (avoids Windows vs Unix binary name mismatch). If hot reload misses saves, `.air.toml` already sets `poll = true` for reliable watching on Windows.

---

## Default Credentials (seed)

| Role  | Email                 | Password  |
|-------|-----------------------|-----------|
| Admin | admin@example.com     | admin123  |
| Staff | staff@example.com     | staff123  |

---

## API Reference

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication
All protected routes require:
```
Authorization: Bearer <token>
```

---

### Endpoints

#### Auth
| Method | Path         | Auth | Description                    |
|--------|--------------|------|--------------------------------|
| POST   | /auth/login  | No   | Login → receive JWT            |
| GET    | /auth/me     | Yes  | Get current user profile       |

#### Users *(admin only)*
| Method | Path         | Description         |
|--------|--------------|---------------------|
| GET    | /users       | List all users      |
| GET    | /users/:id   | Get user by ID      |
| POST   | /users       | Create user         |
| PUT    | /users/:id   | Update user         |
| DELETE | /users/:id   | Delete user         |

#### Devices *(location-isolated)*
| Method | Path            | Description                              |
|--------|-----------------|------------------------------------------|
| GET    | /devices        | List devices (filtered by user access)   |
| GET    | /devices/:id    | Get device (access-controlled)           |
| POST   | /devices        | Create device                            |
| PUT    | /devices/:id    | Update device                            |
| DELETE | /devices/:id    | Delete device                            |

Query param: `?status=online` or `?status=offline`

#### Locations
| Method | Path              | Auth        | Description         |
|--------|-------------------|-------------|---------------------|
| GET    | /locations        | Any         | List all locations  |
| GET    | /locations/:id    | Any         | Get location        |
| POST   | /locations        | Admin only  | Create location     |
| PUT    | /locations/:id    | Admin only  | Update location     |
| DELETE | /locations/:id    | Admin only  | Delete location     |

#### System
| Method | Path      | Description   |
|--------|-----------|---------------|
| GET    | /health   | Health check  |

---

## Role-Based Access Control

| Action                        | Admin | Staff          |
|-------------------------------|-------|----------------|
| Manage users                  | ✅    | ❌             |
| Manage locations              | ✅    | ❌             |
| View/manage devices           | All   | Own locations  |
| Create device in any location | ✅    | Own locations  |

---

## Response Format

All responses follow this envelope:

```json
{
  "success": true,
  "message": "devices retrieved",
  "data": [ ... ]
}
```

Error:
```json
{
  "success": false,
  "error": "forbidden access"
}
```

---

## Swagger / OpenAPI Docs

The spec lives at `docs/swagger.yaml` in the repo. With the API running it is also served at `http://localhost:8080/openapi.yaml`.

- **Postman** — Import → OpenAPI → from file (`docs/swagger.yaml`) or from URL (`http://localhost:8080/openapi.yaml`)
- **Swagger Editor** — https://editor.swagger.io → File → Import URL → `http://localhost:8080/openapi.yaml` (or paste the YAML)
- **Insomnia** — Import → from file → `docs/swagger.yaml`

---

## Makefile Commands

```bash
make run          # run locally
make air          # run with Air hot reload (needs air installed)
make build        # build binary → bin/iot-device-api
make tidy         # go mod tidy
make test         # run tests with race detector
make migrate      # apply migrations to local DB
make docker-up    # start Docker stack
make docker-down  # stop Docker stack
make docker-logs  # tail API logs
```

---

## Development Notes

- **No ORM** — all queries use raw `database/sql` with pgx driver
- **Location isolation** — staff users only see/manage devices in their assigned locations
- **Transaction safety** — `SetLocationAccess` uses a DB transaction to atomically replace location assignments
- **Graceful shutdown** — SIGTERM/SIGINT triggers a 10-second shutdown window
- **Auto-update trigger** — `updated_at` is maintained by a PostgreSQL trigger (no application-side clock drift)

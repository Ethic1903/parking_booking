# Parking Booking Service

Fullstack demo of a parking search and booking platform with REST API, WebSocket updates, and role-based access control.

## Tech stack

- Go 1.22 (net/http)
- PostgreSQL + Squirrel query builder
- JWT authentication + bcrypt password hashing
- WebSocket live updates
- Docker + docker-compose

## Default accounts

- admin / admin123
- operator / operator123
- driver / driver123

## Environment variables

| Name | Default | Purpose |
| --- | --- | --- |
| APP_ADDR | :8080 | HTTP bind address |
| DB_DSN | postgres://postgres:postgres@localhost:5432/parking?sslmode=disable | PostgreSQL DSN |
| JWT_SECRET | dev-secret-change-me | JWT signing key |
| CORS_ORIGIN | http://localhost:8080 | Allowed origins (comma-separated) |

## Run with Docker

```bash
docker compose up --build
```

Open http://localhost:8080 in the browser.

## Run locally

1. Start PostgreSQL and create a database named `parking`.
2. Install Go 1.22.
3. Run:

```bash
go mod tidy
go run ./cmd/parking_booking
```

## API endpoints

- POST /api/login
- GET /api/me
- GET, POST /api/users
- PUT, DELETE /api/users/{id}
- GET, POST /api/lots
- PUT, DELETE /api/lots/{id}
- GET, POST /api/spots
- PUT, DELETE /api/spots/{id}
- GET, POST /api/bookings
- DELETE /api/bookings/{id}
- GET /healthz
- GET /ws/updates

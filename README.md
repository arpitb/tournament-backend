# Tournament Backend MVP

Go-based backend for a tournament app with single-elimination brackets. The API is designed so additional tournament formats can be plugged in without changing routes.

## Stack (why these)
- Go + chi: small, fast, and easy to learn.
- pgx: direct Postgres driver (no ORM magic).
- Format engine interface: add formats by implementing a new engine.

## Quickstart (Docker)
```sh
docker compose up --build
```

API will be available at `http://localhost:8080`.

## Quickstart (Local)
```sh
psql "postgres://postgres:postgres@localhost:5432/tournament?sslmode=disable" -f migrations/001_init.sql
go run ./cmd/server
```

## API Overview
- `GET /healthz`
- Sports
  - `GET /sports`
- Tournaments
  - `POST /tournaments`
  - `GET /tournaments`
  - `GET /tournaments/{id}`
  - `POST /tournaments/{id}/open`
  - `POST /tournaments/{id}/start`
- Players
  - `POST /tournaments/{id}/players`
  - `GET /tournaments/{id}/players`
  - `PATCH /players/{id}` (creates a review request)
- Organizers
  - `POST /tournaments/{id}/organizers`
  - `GET /tournaments/{id}/organizers`
- Player update requests
  - `GET /tournaments/{id}/player-update-requests?status=pending`
  - `POST /player-update-requests/{id}/approve`
  - `POST /player-update-requests/{id}/reject`
- Matches
  - `GET /tournaments/{id}/matches`
  - `POST /matches/{id}/report-result`

## Formats
Formats live in `internal/services/formats`. Add a new format by implementing the `Engine` interface and wiring it in `formats.Get`.

Badminton is seeded with single elimination in `migrations/001_init.sql`.

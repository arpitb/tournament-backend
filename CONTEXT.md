# Tournament Backend Context

## Purpose
MVP backend for a tournament app. Current focus: badminton tournaments with single-elimination brackets. Formats are pluggable via a format engine interface.

## Stack
- Go 1.22
- Router: chi
- DB: Postgres (pgx)
- Migrations: SQL files under `migrations/`
- Format engines: `internal/services/formats`

## Current Status
- Core endpoints implemented: sports, tournaments, players, organizers, matches, player update requests.
- Single-elimination bracket generation + match result reporting implemented.
- Seed data includes badminton + `single_elim` format.
- Dockerfile + docker-compose.yml present (compose plugin not available on current machine).

## How to Run (Local)
- Postgres via Docker:
  - `docker run --name tournament-db -e POSTGRES_PASSWORD=postgres -e POSTGRES_USER=postgres -e POSTGRES_DB=tournament -p 5432:5432 -d postgres:16`
  - Apply schema: `docker exec -i tournament-db psql -U postgres -d tournament < migrations/001_init.sql`
- API:
  - `go run ./cmd/server`
  - Health: `GET http://localhost:8080/healthz`

## Ports
- API: 8080
- Postgres: 5432

## Useful Files
- Postman collection: `postman_collection.json`
- Postgres env file: `postgres.env`
- Schema + seed: `migrations/001_init.sql`

## Key Decisions
- Start with badminton only.
- Tournament format: single elimination (extensible).
- Roles: organizers + players; player updates require organizer approval.
- No auth for MVP.

## Next Steps (Ideas)
- Add tests for bracket creation and approval flow.
- Add tournament format validation responses with clearer errors.
- Add OpenAPI export.

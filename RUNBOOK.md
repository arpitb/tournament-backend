# Tournament Backend Runbook

## Start/Stop
- Start Postgres (Docker):
  - `docker run --name tournament-db -e POSTGRES_PASSWORD=postgres -e POSTGRES_USER=postgres -e POSTGRES_DB=tournament -p 5432:5432 -d postgres:16`
- Stop Postgres:
  - `docker stop tournament-db`
- Remove Postgres container:
  - `docker rm tournament-db`
- Start API:
  - `go run ./cmd/server`

## Apply Schema
- `docker exec -i tournament-db psql -U postgres -d tournament < migrations/001_init.sql`

## Health Check
- `curl http://localhost:8080/healthz`

## Inspect Running API
- `lsof -iTCP:8080 -sTCP:LISTEN`
- Logs: `tail -n 100 /tmp/tournament-api.log`

## Inspect Database
- Connect with psql:
  - `docker exec -it tournament-db psql -U postgres -d tournament`
- Example queries:
  - `SELECT * FROM sports;`
  - `SELECT * FROM tournaments;`
  - `SELECT * FROM players;`

## Troubleshooting
- If Docker daemon isn’t running:
  - Start Docker Desktop and retry.
- If port 5432 is in use:
  - Stop local Postgres or change container port mapping.
- If API fails to connect to DB:
  - Verify `DATABASE_URL` is `postgres://postgres:postgres@localhost:5432/tournament?sslmode=disable`

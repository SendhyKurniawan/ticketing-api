# Ticketing API

A REST API for an internal helpdesk: users report tickets, agents work on them, admins manage everything. Built with Go and Gin.

The project is developed the way a maintenance team works: every change starts as a ticket, lands through a pull request with tests, and is released with a tag and a changelog entry.

## Stack

Go, Gin, GORM, PostgreSQL, log/slog, Docker, GitHub/Gitea Actions.

## Running it

Requirements: Go 1.25+ and Docker.

```bash
cp .env.example .env
docker compose up -d db      # PostgreSQL on :5432
go run ./cmd/api             # http://localhost:8080
```

Or run everything in containers: `docker compose up --build`.

Check it: `curl localhost:8080/healthz`

## Tests

```bash
go test ./...
go test -cover ./...
```

## API

All endpoints live under `/api/v1`. Errors always have the same shape:

```json
{ "error": { "code": "not_found", "message": "resource not found" } }
```

| Method | Path | Status |
|---|---|---|
| `POST` | `/tickets` | done |
| `GET` | `/tickets/{id}` | done |
| `GET` | `/tickets` | planned |
| `PATCH` | `/tickets/{id}/status` | planned |
| `PATCH` | `/tickets/{id}/assignee` | planned |
| `DELETE` | `/tickets/{id}` | planned |
| `POST` | `/auth/register`, `/auth/login` | planned |

Create a ticket (`title` 5–200 chars, `priority` is `low`, `medium` or `high`):

```bash
curl -X POST localhost:8080/api/v1/tickets   -H "Content-Type: application/json"   -d '{"title":"Printer on floor 3 is offline","description":"Shows error E-42","priority":"high","reporter_id":1}'
```

`reporter_id` comes from the request body for now; it will come from the JWT once auth is added.

## Project structure

```
cmd/api/              entry point: config, database, HTTP server, graceful shutdown
internal/
  config/             environment variables
  apperror/           the shared error type and JSON response
  middleware/         request ID, logging
  model/              database models
  repository/         database access (GORM)
  service/            business logic, no HTTP
  handler/            HTTP: binding, validation, status codes
  server/             router and wiring
```

A request flows `handler → service → repository`. Handlers never touch the database and services never touch `gin.Context`, so services are tested with a fake repository.

## Environments

| Environment | Trigger | Config |
|---|---|---|
| dev | local / any branch | `.env` |
| staging (planned) | merge to `main` | environment variables on the server |
| production (planned) | tag `v*` | environment variables on the server |

Today CI runs gofmt, vet, tests and a Docker build on every push; automatic deploys are planned.

Secrets are never committed. `.env` is git-ignored; `.env.example` lists the variables.

## License

[MIT](LICENSE)

# Formigo

A small self-contained forms app with web UI and JSON API.

## Run

- Default (SQLite in the app directory):

```sh
go run .
```

- With flags:

```sh
go run . -addr :8080 -dsn file:data.db
```

Visit:
- Web UI: http://localhost:8080/
- Create form: http://localhost:8080/form/new
- API: http://localhost:8080/api/forms

## Build

```sh
go build .
```

## API

- GET /api/forms → list forms
- GET /api/forms/{id}/answers → list answers
- POST /api/forms/{id}/submit → submit JSON payload

Payload:

```json
{
  "user": "Alice",
  "values": { "1": "value" }
}
```

## Notes
- Graceful shutdown on SIGINT/SIGTERM
- Request logging with request IDs
- CORS is enabled for /api/*
- SQLite WAL + pragmatic pragmas

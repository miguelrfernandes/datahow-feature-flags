# Feature Flags Service

A REST API for managing feature flags. Flags can be toggled globally or overridden per user, without redeployment.

## Quick Start

### Running locally

Ensure you have Go 1.22+ installed.

```bash
# Run the application
make run

# Run with custom port
PORT=9090 make run
```

### Running with Docker

You can run the application using Docker, which uses a multi-stage build to create a tiny, secure, scratch-based image.

```bash
# Build the image
make docker-build

# Run the container (binds to port 8080)
make docker-run
```

The server starts on port 8080 (override with `PORT` env var).

## Run Tests

```bash
make test
```

## API Reference

### Create a flag

```bash
curl -X POST localhost:8080/flags \
  -H "Content-Type: application/json" \
  -d '{"key": "new-dashboard", "name": "New Dashboard", "enabled": false}'
```

### Get a flag

```bash
curl localhost:8080/flags/new-dashboard
```

### List all flags

```bash
curl localhost:8080/flags
```

### Set a flag globally

```bash
curl -X PUT localhost:8080/flags/new-dashboard/global \
  -H "Content-Type: application/json" \
  -d '{"enabled": true}'
```

### Set a flag for a user

```bash
curl -X PUT localhost:8080/flags/new-dashboard/users/alice \
  -H "Content-Type: application/json" \
  -d '{"enabled": true}'
```

### Remove a user override

```bash
curl -X DELETE localhost:8080/flags/new-dashboard/users/alice
```

### Evaluate a flag for a user

```bash
curl localhost:8080/flags/new-dashboard/evaluate/alice
```

Response:

```json
{
  "key": "new-dashboard",
  "user_id": "alice",
  "enabled": true,
  "reason": "user_override"
}
```

The `reason` field shows which rule determined the result: `"global"` or `"user_override"`.

## Design Decisions

### Language: Go (standard library only)

No external dependencies. Go 1.22 introduced method-based routing in `net/http` (`"GET /flags/{key}"`), which removes the need for a third-party router. The result is a project with zero dependency management overhead and straightforward code that anyone familiar with Go can read.

### Architecture: handler → service → store

Three layers, each with a single responsibility:

- **handler** — HTTP concerns: request parsing, response serialization, status codes.
- **service** — Business logic: validation, evaluation order, CRUD orchestration.
- **store** — Persistence: an interface (`Store`) with an in-memory implementation behind a `sync.RWMutex`.

The `Store` interface means swapping in PostgreSQL (or any other backend) is a matter of writing one new file that satisfies the interface. No other code changes.

### Data model

A `FeatureFlag` stores its key, human-readable name, global enabled state, and a `map[string]bool` of per-user overrides. This collocates the flag and its overrides in one object, which keeps reads simple and avoids joins.

For a production system with millions of users per flag, the overrides would live in a separate table. At this scale, the map-in-struct model is clear and correct.

### Evaluation logic

The spec says: "Global enabled/disabled state → User-level override." I interpreted this as the override taking precedence over the global state when present. The evaluation function checks for a user override first; if none exists, it falls back to the global state.

The response includes a `reason` field (`"global"` or `"user_override"`) so callers can understand _why_ a flag is on or off. This is free to add and useful for debugging.

### Error handling

- `409 Conflict` for duplicate flag keys (not `400`, since the request is valid — the conflict is with existing state).
- `404 Not Found` for missing flags.
- `400 Bad Request` for malformed JSON or failed validation.
- JSON error responses with a consistent `{"error": "message"}` shape.

### Concurrency

The in-memory store uses `sync.RWMutex` — multiple concurrent reads, exclusive writes. The get-then-update pattern in the service layer is safe because each store method acquires its own lock. For a production system, I'd either use a database with proper transactions or add a flag-level locking mechanism.

## What I'd add with more time

- **Persistent storage** — PostgreSQL behind the same `Store` interface.
- **Percentage rollouts** — Enable a flag for X% of users based on a hash of the user ID.
- **Flag metadata** — Description, tags, environment scoping.
- **Audit log** — Who changed what, when.
- **API versioning** — `/v1/flags/...`
- **OpenAPI spec** — Auto-generated from handler annotations.

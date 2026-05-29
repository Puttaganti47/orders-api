# Orders API

A simplified RESTful API in Go for managing project orders, built for the Russ Bassett Corporation technical exercise. It supports creating, retrieving, updating, deleting, and listing orders, with in-memory storage, input validation, meaningful error handling, and API-key authentication.

The implementation uses **only the Go standard library** (`net/http` with the Go 1.22 method-aware router), so there are no third-party dependencies to install.

## Requirements

- Go 1.22 or newer (for the standard-library router with method/path patterns), **or**
- Docker

## Order model

| Field          | Type   | Notes                                            |
| -------------- | ------ | ------------------------------------------------ |
| `id`           | string | Server-generated; do not send on create          |
| `client_name`  | string | Required                                         |
| `project_type` | string | Required                                         |
| `status`       | string | Required; one of `Pending`, `In Progress`, `Completed` |
| `delivery_date`| string | Required; `YYYY-MM-DD`                            |

## Endpoints

| Method | Path             | Description                                  |
| ------ | ---------------- | -------------------------------------------- |
| POST   | `/orders`        | Create a new order                           |
| GET    | `/orders/{id}`   | Retrieve an order by ID                      |
| PUT    | `/orders/{id}`   | Update an order by ID                        |
| DELETE | `/orders/{id}`   | Delete an order by ID                        |
| GET    | `/orders`        | List all orders; optional `?status=` filter  |
| GET    | `/health`        | Health check (no auth required)              |

All `/orders` endpoints require an API key in the `X-API-Key` header.

## Running locally

```bash
# From the project root
API_KEY=my-secret-key go run .
```

The server listens on port `8080` by default (override with `PORT`).

If `API_KEY` is not set, it falls back to the insecure default `dev-secret-key` and logs a warning. Set your own key in any real use.

## Running the tests

```bash
go test ./...
```

This runs unit tests for the create endpoint (success and validation failure) and the in-memory store.

## Running with Docker

```bash
docker build -t orders-api .
docker run -p 8080:8080 -e API_KEY=my-secret-key orders-api
```

## Example requests

Assuming `API_KEY=my-secret-key`:

```bash
# Create an order
curl -s -X POST http://localhost:8080/orders \
  -H "X-API-Key: my-secret-key" \
  -H "Content-Type: application/json" \
  -d '{
        "client_name": "Acme Corp",
        "project_type": "Control Room Console",
        "status": "Pending",
        "delivery_date": "2026-09-01"
      }'

# Retrieve an order (replace 1 with the returned id)
curl -s http://localhost:8080/orders/1 -H "X-API-Key: my-secret-key"

# Update an order
curl -s -X PUT http://localhost:8080/orders/1 \
  -H "X-API-Key: my-secret-key" \
  -H "Content-Type: application/json" \
  -d '{
        "client_name": "Acme Corp",
        "project_type": "Control Room Console",
        "status": "In Progress",
        "delivery_date": "2026-09-15"
      }'

# List all orders
curl -s http://localhost:8080/orders -H "X-API-Key: my-secret-key"

# List only completed orders
curl -s "http://localhost:8080/orders?status=Completed" -H "X-API-Key: my-secret-key"

# Delete an order
curl -s -X DELETE http://localhost:8080/orders/1 -H "X-API-Key: my-secret-key"
```

## Error handling

Errors are returned as JSON with an `error` message and, for validation failures, a `details` array:

```json
{
  "error": "validation failed",
  "details": [
    "client_name is required",
    "status must be one of: Pending, In Progress, Completed"
  ]
}
```

Status codes used: `200 OK`, `201 Created`, `204 No Content`, `400 Bad Request`, `401 Unauthorized`, `404 Not Found`.

## Project structure

```
orders-api/
├── go.mod              # Go module (no external deps)
├── order.go            # Order model, status enum, validation
├── store.go            # Thread-safe in-memory store
├── handlers.go         # HTTP handlers for each endpoint
├── auth.go             # API-key authentication middleware
├── main.go             # Router wiring and server startup
├── handlers_test.go    # Unit tests
├── Dockerfile          # Multi-stage container build
└── README.md
```

## Design notes

- **In-memory store** is guarded by a `sync.RWMutex` so it is safe under concurrent requests. The store's method set (Create/Get/Update/Delete/List) is the natural seam to swap in a real database later without touching the handlers.
- **Validation** lives on the model so both create and update share the same rules.
- **Auth** uses a constant-time comparison to avoid timing side channels.
- **Health check** is intentionally left unauthenticated so orchestrators (e.g. Kubernetes) can probe it.

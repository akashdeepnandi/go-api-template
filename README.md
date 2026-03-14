# Go API Template

A minimal **Golang API starter template** demonstrating clean project structure,
database design patterns, dependency injection, and composable service architecture.

Designed to be simple, practical, and easy to extend.

---

## Technologies

- [Go](https://go.dev/)
- [PostgreSQL](https://www.postgresql.org/)
- [Docker](https://www.docker.com/)
- [sqlc](https://sqlc.dev/)
- [goose](https://github.com/pressly/goose) — database migrations

---

## Generate Database Queries

After updating SQL queries:

```bash
sqlc generate
```

---

## Project Structure

```bash
├── cmd
│   ├── api.go
│   └── main.go
├── compose.yaml
├── go.mod
├── go.sum
├── internal
│   ├── adapters
│   │   └── postgresql
│   │       ├── migrations
│   │       │   ├── 00001_create_products.sql
│   │       │   └── 00002_create_orders.sql
│   │       └── sqlc
│   │           ├── db.go
│   │           ├── models.go
│   │           ├── querier.go
│   │           ├── queries.sql
│   │           └── queries.sql.go
│   ├── env
│   │   └── env.go
│   ├── json
│   │   └── json.go
│   ├── orders
│   │   ├── handlers.go
│   │   ├── service.go
│   │   └── types.go
│   └── products
│       ├── handlers.go
│       └── service.go
├── README.md
├── .env
└── sqlc.yaml
```

---

## Core Packages

### `cmd`

Application entry point.

Responsible for:

- API initialization
- middleware setup
- router configuration
- logger setup
- database initialization

### `internal/adapters/postgresql`

Database adapter for **PostgreSQL**.

Contains:

- migration files
- SQL queries
- generated Go models and query code from **sqlc**

### `internal/env`

Utility package for environment variable loading and configuration.

### `internal/json`

Helper utilities for JSON encoding and decoding in API handlers.

### `internal/products` and `internal/orders`

Feature modules.

Each module contains:

- `handlers.go` — HTTP handlers
- `service.go` — business logic and database interactions
- `types.go` — request/response types (when required)

---

## Project Setup

### Prerequisites

Install the following:

- [Go](https://go.dev/doc/install)
- [Docker](https://docs.docker.com/get-docker/)
- [sqlc](https://docs.sqlc.dev/en/latest/overview/install.html)
- [goose](https://github.com/pressly/goose)

Example installation:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Project tested with:

```bash
> go version
go version go1.26.1 linux/amd64
```

---

## Environment Setup

Create a `.env` file in the project root.

Example:

```bash
GOOSE_DBSTRING="postgres://postgres:postgres@127.0.0.1:15432/postgres"
GOOSE_DRIVER=postgres
GOOSE_MIGRATION_DIR=./internal/adapters/postgresql/migrations/
```

---

## Development Workflow

Start the development database:

```bash
docker compose up -d
```

Generate database query code:

```bash
sqlc generate
```

Run database migrations:

```bash
goose up
```

Start the API server:

```bash
go run ./cmd/*.go
```

---

## Creating New Migrations

```bash
goose -s create -dir ./internal/adapters/postgresql/migrations/ \
  create_products sql
```

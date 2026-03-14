# About

A Golang E-commerce Project

## Generate Queries

```bash
sqlc generate
```

## Project Structure

```bash
├── cmd
│   ├── api.go
│   └── main.go
├── compose.yaml
├── go.mod
├── go.sum
├── internal
│   ├── adapters
│   │   └── postgresql
│   │       ├── migrations
│   │       │   ├── 00001_create_products.sql
│   │       │   └── 00002_create_orders.sql
│   │       └── sqlc
│   │           ├── db.go
│   │           ├── models.go
│   │           ├── querier.go
│   │           ├── queries.sql
│   │           └── queries.sql.go
│   ├── env
│   │   └── env.go
│   ├── json
│   │   └── json.go
│   ├── orders
│   │   ├── handlers.go
│   │   ├── service.go
│   │   └── types.go
│   └── products
│       ├── handlers.go
│       └── service.go
├── README.md
├── .env
└── sqlc.yaml
```

## Core Packages

1. cmd - The main project entrypoint. Contains the API setup - middlewares,
   routers, logger, db setup.
2. internal/adapters - containers database setup, specifically for postgres.
   Contains queries and models generated from sql with sqlc uses `sqlc.yaml`
   to configure input and output folders.
3. json, env - helper packages to handle json encode, decode operations
   for api and env setup for the project
4. products, orders - contains handlers.go as api routes handler,
   service.go contains business logic and db calls.

## Project Setup

### Prerequisites Setup Installation

- Install golang, docker

Packages for db code generation and migrations

```bash
# For installing sqlc which generates golang queries
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# For installing goose which handles migrations for your project
go install github.com/pressly/goose/v3/cmd/goose@latest
```

### Environment Setup

Create an environment file - `.env` in project root

Example Setup

```bash
GOOSE_DBSTRING="postgres://postgres:postgres@127.0.0.1:15432/postgres"
GOOSE_DRIVER=postgres
GOOSE_MIGRATION_DIR=./internal/adapters/postgresql/migrations/

```

### Workflow

```bash
docker compose up -d # Starts the postgres server
sqlc generate # For generating new db queries
goose up # For running migrations
go run ./cmd/*.go # For starting the API server
```

### Generating Migrations

```bash
goose -s create -dir ./internal/adapters/postgresql/migrations/ \
  create_products sql
```

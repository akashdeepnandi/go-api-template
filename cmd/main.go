package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/akashdeepnandi/go-ecommerce/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	// Logging setup
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config{
		addr: ":8000",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "postgres://postgres:postgres@localhost:15432/postgres"),
		},
	}

	// Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		slog.Error("DB connection failed", "error", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)
	slog.Info("Database Connection success!")

	api := application{
		config: cfg,
		db:     conn,
	}

	if err := api.run(api.mount()); err != nil {
		slog.Error("Server has failed to start", "error", err)
		os.Exit(1)
	}
}

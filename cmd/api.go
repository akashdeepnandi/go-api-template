package main

import (
	"log"
	"net/http"
	"time"

	repo "github.com/akashdeepnandi/go-ecommerce/internal/adapters/postgresql/sqlc"
	"github.com/akashdeepnandi/go-ecommerce/internal/orders"
	"github.com/akashdeepnandi/go-ecommerce/internal/products"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

type application struct {
	config config
	// logger
	db *pgx.Conn
}

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// Middlewares Handlers
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Status Up!"))
	})

	productsService := products.NewService(repo.New(app.db))
	productsHanlder := products.NewHandler(productsService)

	r.Get("/products", productsHanlder.ListProducts)

	ordersService := orders.NewService(repo.New(app.db), app.db)
	ordersHanlder := orders.NewHandler(ordersService)

	r.Post("/orders", ordersHanlder.PlaceOrder)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("Server listenining at PORT %s", app.config.addr)

	return srv.ListenAndServe()
}

type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}

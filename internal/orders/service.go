package orders

import (
	"context"
	"errors"
	"fmt"

	repo "github.com/akashdeepnandi/go-ecommerce/internal/adapters/postgresql/sqlc"
	"github.com/jackc/pgx/v5"
)

var (
	ErrProductNotFound = errors.New("Product Not Found")
	ErrProductNoStock  = errors.New("Product out of stock")
)

type Service interface {
	PlaceOrder(ctx context.Context, params createOrderParams) (repo.Order, error)
}

type svc struct {
	repo *repo.Queries
	db   *pgx.Conn
}

func NewService(repo *repo.Queries, db *pgx.Conn) Service {
	return &svc{repo: repo, db: db}
}

func (s *svc) PlaceOrder(ctx context.Context, params createOrderParams) (repo.Order, error) {
	if params.CustomerID == 0 {
		return repo.Order{}, fmt.Errorf("Customer ID is required")
	}

	if len(params.Items) == 0 {
		return repo.Order{}, fmt.Errorf("Order Items is required")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return repo.Order{}, err
	}

	defer tx.Rollback(ctx)
	qtx := s.repo.WithTx(tx)

	// create an order
	order, err := qtx.CreateOrder(ctx, params.CustomerID)
	if err != nil {
		return repo.Order{}, err
	}

	for _, item := range params.Items {
		product, err := qtx.FindProductByID(ctx, item.ProductId)
		if err != nil {
			return repo.Order{}, ErrProductNotFound
		}

		if product.Quantity < item.Quantity {
			return repo.Order{}, ErrProductNoStock
		}

		// create order item
		_, err = qtx.CreateOrderItem(ctx, repo.CreateOrderItemParams{
			OrderID:      order.ID,
			ProductID:    item.ProductId,
			Quantity:     item.Quantity,
			PriceInCents: item.PriceInCents,
		})
		if err != nil {
			return repo.Order{}, err
		}
	}

	tx.Commit(ctx)
	return order, nil
}

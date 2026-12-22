package order

import (
	"context"
	"database/sql"

	"github.com/huguescodeur/ecom/internal/cart"
	"github.com/huguescodeur/ecom/internal/product"
)

type Service struct {
	db   *sql.DB
	repo Repository
}

func NewService(db *sql.DB, r Repository) *Service {
	return &Service{db: db, repo: r}
}

func (s *Service) Checkout(ctx context.Context, userID int64) (*Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	cartRepo := cart.NewRepository(tx)
	orderRepo := NewRepository(tx)
	productRepo := product.NewRepository(tx)

	items, err := cartRepo.GetDetailsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, ErrCartEmpty
	}

	var totalAmount int
	for _, item := range items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidQuantity
		}

		item.TotalPrice = int(item.UnitPrice) * item.Quantity
		totalAmount += int(item.TotalPrice)
	}

	order, err := orderRepo.Create(ctx, userID, totalAmount)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		orderItem := &OrderItem{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		}

		if _, err := orderRepo.CreateItem(ctx, orderItem); err != nil {
			return nil, err
		}

		if _, err := productRepo.Decrease(ctx, item.ProductID, item.Quantity); err != nil {
			return nil, err
		}
	}

	if err := cartRepo.ClearItemsByUserID(ctx, userID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return order, nil
}

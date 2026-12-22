package order

import (
	"context"
	"database/sql"
)

type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Repository interface {
	Create(ctx context.Context, userID int64, amount int) (*Order, error)
	CreateItem(ctx context.Context, orderItem *OrderItem) (*OrderItem, error)
}

type repository struct {
	db DBTX
}

func NewRepository(db DBTX) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, userID int64, amount int) (*Order, error) {
	q := `
		INSERT INTO orders (user_id, total_amount)
		VALUES ($1, $2)
		RETURNING id, user_id, total_amount, status, created_at
	`
	var o Order
	err := r.db.QueryRowContext(ctx, q, userID, amount).Scan(
		&o.ID,
		&o.UserID,
		&o.TotalAmount,
		&o.Status,
		&o.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *repository) CreateItem(ctx context.Context, i *OrderItem) (*OrderItem, error) {
	q := `
		INSERT INTO order_items (order_id, product_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4)
		RETURNING id, order_id, product_id, quantity, unit_price
	`
	err := r.db.QueryRowContext(ctx, q, i.OrderID, i.ProductID, i.Quantity, i.UnitPrice).Scan(
		&i.ID,
		&i.OrderID,
		&i.ProductID,
		&i.Quantity,
		&i.UnitPrice,
	)
	if err != nil {
		return nil, err
	}

	return i, nil
}

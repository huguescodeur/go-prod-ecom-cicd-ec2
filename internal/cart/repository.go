package cart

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
	GetByUserID(ctx context.Context, userID int64) (*Cart, error)
	GetDetailsByUserID(ctx context.Context, userID int64) ([]*CartItemDetail, error)
	Add(ctx context.Context, cart *Cart) (*Cart, error)
	AddItem(ctx context.Context, cartItem *CartItem) (*CartItem, error)
	UpdateItem(ctx context.Context, quantity int, itemID, userID int64) (int, error)
	DeleteItem(ctx context.Context, itemID, userID int64) error
	ClearItemsByUserID(ctx context.Context, userID int64) error
}

type repository struct {
	db DBTX
}

func NewRepository(db DBTX) Repository {
	return &repository{db: db}
}

func (r *repository) GetByUserID(ctx context.Context, userID int64) (*Cart, error) {
	q := `
		SELECT id, user_id, created_at, updated_at
		FROM carts
		WHERE user_id = $1
	`
	var c Cart
	err := r.db.QueryRowContext(ctx, q, userID).Scan(
		&c.ID, &c.UserID,
		&c.CreatedAt,
		&c.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &c, nil
}

func (r *repository) GetDetailsByUserID(ctx context.Context, userID int64) ([]*CartItemDetail, error) {
	q := `
		SELECT ci.product_id, p.name, p.price, ci.quantity
		FROM cart_items ci 
		INNER JOIN products p 
		ON ci.product_id = p.id
		INNER JOIN carts c
		ON ci.cart_id = c.id
		WHERE c.user_id = $1
	`
	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items = make([]*CartItemDetail, 0)
	for rows.Next() {
		var item CartItemDetail
		if err := rows.Scan(&item.ProductID, &item.ProductName, &item.UnitPrice, &item.Quantity); err != nil {
			return nil, err
		}

		item.TotalPrice = int(item.UnitPrice) * item.Quantity

		items = append(items, &item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *repository) Add(ctx context.Context, c *Cart) (*Cart, error) {
	q := `
		INSERT INTO carts (user_id)
		VALUES ($1)
		RETURNING id, user_id, created_at, updated_at
	`
	err := r.db.QueryRowContext(ctx, q, c.UserID).Scan(&c.ID, &c.UserID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return c, nil
}

func (r *repository) AddItem(ctx context.Context, ci *CartItem) (*CartItem, error) {
	q := `
		INSERT INTO cart_items (cart_id, product_id, quantity)
		VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, product_id)
		DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity
		RETURNING id, cart_id, product_id, quantity
	`
	err := r.db.QueryRowContext(ctx, q, ci.CartID, ci.ProductID, ci.Quantity).Scan(
		&ci.ID,
		&ci.CartID,
		&ci.ProductID,
		&ci.Quantity,
	)
	if err != nil {
		return nil, err
	}

	return ci, nil
}

func (r *repository) UpdateItem(ctx context.Context, quantity int, itemID, userID int64) (int, error) {
	q := `
		UPDATE cart_items
		SET quantity = $1
		WHERE id = $2
		AND cart_id IN (
			SELECT id FROM carts WHERE user_id = $3
		)
		RETURNING quantity
	`
	var item CartItemDetail
	if err := r.db.QueryRowContext(ctx, q, quantity, itemID, userID).Scan(&item.Quantity); err != nil {
		if err == sql.ErrNoRows {
			return 0, ErrNotFound
		}

		return 0, err
	}

	return item.Quantity, nil
}

func (r *repository) DeleteItem(ctx context.Context, itemID, userID int64) error {
	q := `
		DELETE FROM cart_items
		WHERE id = $1
		AND cart_id IN (
			SELECT id FROM carts WHERE user_id = $2
		)
	`
	res, err := r.db.ExecContext(ctx, q, itemID, userID)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *repository) ClearItemsByUserID(
	ctx context.Context,
	userID int64,
) error {
	q := `
        DELETE FROM cart_items
        WHERE cart_id IN (
            SELECT id FROM carts WHERE user_id = $1
        )
    `

	row, err := r.db.ExecContext(ctx, q, userID)
	if err != nil {
		return err
	}

	n, err := row.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}

	return err
}

package product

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
	Create(ctx context.Context, p *Product) (*Product, error)
	GetByID(ctx context.Context, id int) (*Product, error)
	Decrease(ctx context.Context, productID int64, quantity int) (*Product, error)
}

type repository struct {
	db DBTX
}

func NewRepository(db DBTX) Repository {
	return &repository{db: db}
}

func (r *repository) Decrease(ctx context.Context, productID int64, quantity int) (*Product, error) {
	q := `
		UPDATE products
		SET stock = stock - $1
		WHERE id = $2 AND stock >= $1
		RETURNING id, name, description, price, stock, created_at
	`
	var p Product
	err := r.db.QueryRowContext(ctx, q, quantity, productID).Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.Stock,
		&p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			var name string
			var stock int
			_ = r.db.QueryRowContext(ctx, `SELECT name, stock FROM products WHERE id = $1`, productID).Scan(&name, &stock)
			return nil, &ErrInsufficientStock{ProductName: name, Available: stock}
		}
		return nil, err
	}

	return &p, nil
}

func (r *repository) Create(ctx context.Context, p *Product) (*Product, error) {
	q := `
		INSERT INTO products (name, description, price, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, description, price, stock, created_at
	`
	err := r.db.QueryRowContext(ctx, q, p.Name, p.Description, p.Price, p.Stock).Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.Stock,
		&p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return p, nil
}

func (r *repository) GetByID(ctx context.Context, id int) (*Product, error) {
	q := `
		SELECT id, name, description, price, stock, created_at
		FROM products
		WHERE id = $1
	`
	var p Product
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.Stock,
		&p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrProductNotFound
		}

		return nil, err
	}

	return &p, nil
}

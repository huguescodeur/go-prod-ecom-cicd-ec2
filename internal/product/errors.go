package product

import (
	"errors"
	"fmt"
)

type ErrInsufficientStock struct {
	ProductName string
	Available   int
}

func (e *ErrInsufficientStock) Error() string {
	return fmt.Sprintf("stock insufisant: product %s, disponible %d", e.ProductName, e.Available)
}

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrProductNameRequired = errors.New("product name is required")
	ErrProductPriceInvalid = errors.New("product price must be positive")
	ErrProductStockInvalid = errors.New("product stock cannot be negative")
)

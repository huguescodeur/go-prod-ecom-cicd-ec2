package order

import (
	"errors"
)

var (
	ErrCartEmpty       = errors.New("Cart is empty")
	ErrInvalidQuantity = errors.New("invalid quantity for product")
)

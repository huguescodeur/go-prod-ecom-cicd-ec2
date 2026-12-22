package cart

import "errors"

var (
	ErrNotFound    = errors.New("not found")
	ErrQuantity    = errors.New("quantity must greater than 0")
	ErrorProductID = errors.New("invalid or missing product id")
)

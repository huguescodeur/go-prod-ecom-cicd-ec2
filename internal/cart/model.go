package cart

import "time"

type Cart struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"userID"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CartItem struct {
	ID        int64 `json:"id"`
	CartID    int64 `json:"cartID"`
	ProductID int64 `json:"productID"`
	Quantity  int   `json:"quantity"`
}

type CartItemDetail struct {
	ProductID   int64  `json:"productID"`
	ProductName string `json:"productName"`
	UnitPrice   int64  `json:"unitPrice"`
	Quantity    int    `json:"quantity"`
	TotalPrice  int    `json:"totalPrice"`
}

package order

import "time"

type Order struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"userID"`
	TotalAmount int       `json:"totalAmount"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type OrderItem struct {
	ID        int64 `json:"id"`
	OrderID   int64 `json:"orderID"`
	ProductID int64 `json:"productID"`
	Quantity  int   `json:"quantity"`
	UnitPrice int64 `json:"unitPrice"`
}

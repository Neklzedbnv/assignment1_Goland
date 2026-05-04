package domain

import "time"

type Order struct {
	ID            int64     `json:"id"`
	Item          string    `json:"item"`
	Quantity      int       `json:"quantity"`
	Price         int64     `json:"price"`
	CustomerEmail string    `json:"customer_email"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreateOrderRequest struct {
	Item          string `json:"item" binding:"required"`
	Quantity      int    `json:"quantity" binding:"required,min=1"`
	Price         int64  `json:"price" binding:"required,min=1"`
	CustomerEmail string `json:"customer_email" binding:"required,email"`
}

type PaymentRequest struct {
	OrderID int64  `json:"order_id"`
	Amount  int64  `json:"amount"`
	Item    string `json:"item"`
}

type PaymentResponse struct {
	ID      int64  `json:"id"`
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

type PaymentStats struct {
	TotalCount      int64 `json:"total_count"`
	AuthorizedCount int64 `json:"authorized_count"`
	DeclinedCount   int64 `json:"declined_count"`
	TotalAmount     int64 `json:"total_amount"`
}

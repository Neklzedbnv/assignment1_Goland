package domain

import "time"

type Payment struct {
	ID            int64     `json:"id"`
	OrderID       int64     `json:"order_id"`
	Amount        int64     `json:"amount"`
	CustomerEmail string    `json:"customer_email"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreatePaymentRequest struct {
	OrderID       int64  `json:"order_id" binding:"required"`
	Amount        int64  `json:"amount" binding:"required,min=1"`
	Item          string `json:"item"`
	CustomerEmail string `json:"customer_email" binding:"required,email"`
}

type PaymentStats struct {
	TotalCount      int64 `json:"total_count"`
	AuthorizedCount int64 `json:"authorized_count"`
	DeclinedCount   int64 `json:"declined_count"`
	TotalAmount     int64 `json:"total_amount"`
}

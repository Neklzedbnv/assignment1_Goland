package domain

import "time"


type Payment struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	Amount    int64     `json:"amount"` 
	Status    string    `json:"status"` 
	CreatedAt time.Time `json:"created_at"`
}


type CreatePaymentRequest struct {
	OrderID int64  `json:"order_id" binding:"required"`
	Amount  int64  `json:"amount" binding:"required,min=1"`
	Item    string `json:"item"`
}

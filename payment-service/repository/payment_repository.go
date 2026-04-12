package repository

import (
	"database/sql"
	"fmt"
	"payment-service/domain"
)


type PaymentRepository struct {
	db *sql.DB
}


func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}


func (r *PaymentRepository) Create(payment *domain.Payment) error {
	query := `INSERT INTO payments (order_id, amount, status, created_at)
			  VALUES ($1, $2, $3, $4) RETURNING id`
	err := r.db.QueryRow(query, payment.OrderID, payment.Amount, payment.Status, payment.CreatedAt).Scan(&payment.ID)
	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}
	return nil
}


func (r *PaymentRepository) GetByOrderID(orderID int64) (*domain.Payment, error) {
	payment := &domain.Payment{}
	query := `SELECT id, order_id, amount, status, created_at FROM payments WHERE order_id = $1`
	err := r.db.QueryRow(query, orderID).Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.Status, &payment.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment not found for order %d", orderID)
		}
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	return payment, nil
}

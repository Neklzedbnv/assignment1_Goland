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
	query := `INSERT INTO payments (order_id, amount, customer_email, status, created_at)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := r.db.QueryRow(query, payment.OrderID, payment.Amount, payment.CustomerEmail, payment.Status, payment.CreatedAt).Scan(&payment.ID)
	if err != nil {
		return fmt.Errorf("failed to create payment: %w", err)
	}
	return nil
}

func (r *PaymentRepository) GetByOrderID(orderID int64) (*domain.Payment, error) {
	payment := &domain.Payment{}
	query := `SELECT id, order_id, amount, customer_email, status, created_at FROM payments WHERE order_id = $1`
	err := r.db.QueryRow(query, orderID).Scan(&payment.ID, &payment.OrderID, &payment.Amount, &payment.CustomerEmail, &payment.Status, &payment.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("payment not found for order %d", orderID)
		}
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}
	return payment, nil
}

func (r *PaymentRepository) GetStats() (*domain.PaymentStats, error) {
	stats := &domain.PaymentStats{}
	query := `SELECT
		COUNT(*) AS total_count,
		COUNT(*) FILTER (WHERE status = 'Authorized') AS authorized_count,
		COUNT(*) FILTER (WHERE status = 'Declined') AS declined_count,
		COALESCE(SUM(amount), 0) AS total_amount
	FROM payments`
	err := r.db.QueryRow(query).Scan(
		&stats.TotalCount,
		&stats.AuthorizedCount,
		&stats.DeclinedCount,
		&stats.TotalAmount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment stats: %w", err)
	}
	return stats, nil
}

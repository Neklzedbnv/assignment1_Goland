package repository

import (
	"database/sql"
	"fmt"
)

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) SaveNotification(orderID int64, customerEmail, status string, amount int64, messageID string) error {
	query := `INSERT INTO notifications (order_id, customer_email, status, amount, message_id)
			  VALUES ($1, $2, $3, $4, $5)`
	if _, err := r.db.Exec(query, orderID, customerEmail, status, amount, messageID); err != nil {
		return fmt.Errorf("failed to save notification: %w", err)
	}
	return nil
}

func (r *NotificationRepository) MarkMessageProcessed(messageID string) (bool, error) {
	query := `INSERT INTO processed_messages (message_id) VALUES ($1) ON CONFLICT DO NOTHING`
	result, err := r.db.Exec(query, messageID)
	if err != nil {
		return false, fmt.Errorf("failed to mark message processed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to check affected rows: %w", err)
	}

	return rowsAffected == 1, nil
}

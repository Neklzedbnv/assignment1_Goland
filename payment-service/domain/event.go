package domain

// PaymentCompletedEvent is published to the broker after a successful payment.
type PaymentCompletedEvent struct {
	OrderID       int64  `json:"order_id"`
	Amount        int64  `json:"amount"`
	CustomerEmail string `json:"customer_email"`
	Status        string `json:"status"`
	MessageID     string `json:"message_id"`
}

// PaymentEventPublisher publishes payment events to external broker infrastructure.
type PaymentEventPublisher interface {
	PublishPaymentCompleted(event PaymentCompletedEvent) error
	Close() error
}

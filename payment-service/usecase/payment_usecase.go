package usecase

import (
	"fmt"
	"payment-service/domain"
	"payment-service/repository"
	"time"

	"github.com/google/uuid"
)

type PaymentUsecase struct {
	repo      *repository.PaymentRepository
	publisher domain.PaymentEventPublisher
}

func NewPaymentUsecase(repo *repository.PaymentRepository, publisher domain.PaymentEventPublisher) *PaymentUsecase {
	return &PaymentUsecase{repo: repo, publisher: publisher}
}

func (u *PaymentUsecase) ProcessPayment(req domain.CreatePaymentRequest) (*domain.Payment, error) {

	status := "Authorized"
	if req.Amount > 100000 {
		status = "Declined"
	}

	payment := &domain.Payment{
		OrderID:       req.OrderID,
		Amount:        req.Amount,
		CustomerEmail: req.CustomerEmail,
		Status:        status,
		CreatedAt:     time.Now(),
	}

	err := u.repo.Create(payment)
	if err != nil {
		return nil, fmt.Errorf("could not process payment: %w", err)
	}

	if payment.Status == "Authorized" && u.publisher != nil {
		event := domain.PaymentCompletedEvent{
			OrderID:       payment.OrderID,
			Amount:        payment.Amount,
			CustomerEmail: payment.CustomerEmail,
			Status:        payment.Status,
			MessageID:     uuid.NewString(),
		}

		if err := u.publisher.PublishPaymentCompleted(event); err != nil {
			return nil, fmt.Errorf("payment saved but event publish failed: %w", err)
		}
	}

	return payment, nil
}

func (u *PaymentUsecase) GetPaymentByOrderID(orderID int64) (*domain.Payment, error) {
	return u.repo.GetByOrderID(orderID)
}

func (u *PaymentUsecase) GetPaymentStats() (*domain.PaymentStats, error) {
	return u.repo.GetStats()
}

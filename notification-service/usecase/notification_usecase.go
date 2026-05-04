package usecase

import (
	"fmt"
	"notification-service/domain"
	"notification-service/repository"
)

type NotificationUsecase struct {
	repo *repository.NotificationRepository
}

func NewNotificationUsecase(repo *repository.NotificationRepository) *NotificationUsecase {
	return &NotificationUsecase{repo: repo}
}

func (u *NotificationUsecase) HandlePaymentCompleted(event domain.PaymentCompletedEvent) (bool, error) {
	if event.MessageID == "" {
		return false, fmt.Errorf("message_id is required")
	}

	// First write message_id into a uniqueness-constrained table for idempotency.
	inserted, err := u.repo.MarkMessageProcessed(event.MessageID)
	if err != nil {
		return false, err
	}

	if !inserted {
		return true, nil
	}

	if err := u.repo.SaveNotification(event.OrderID, event.CustomerEmail, event.Status, event.Amount, event.MessageID); err != nil {
		return false, err
	}

	return false, nil
}

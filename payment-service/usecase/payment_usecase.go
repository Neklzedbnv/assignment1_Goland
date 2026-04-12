package usecase

import (
	"fmt"
	"payment-service/domain"
	"payment-service/repository"
	"time"
)


type PaymentUsecase struct {
	repo *repository.PaymentRepository
}


func NewPaymentUsecase(repo *repository.PaymentRepository) *PaymentUsecase {
	return &PaymentUsecase{repo: repo}
}


func (u *PaymentUsecase) ProcessPayment(req domain.CreatePaymentRequest) (*domain.Payment, error) {
	
	status := "Authorized"
	if req.Amount > 100000 {
		status = "Declined"
	}

	payment := &domain.Payment{
		OrderID:   req.OrderID,
		Amount:    req.Amount,
		Status:    status,
		CreatedAt: time.Now(),
	}

	err := u.repo.Create(payment)
	if err != nil {
		return nil, fmt.Errorf("could not process payment: %w", err)
	}

	return payment, nil
}


func (u *PaymentUsecase) GetPaymentByOrderID(orderID int64) (*domain.Payment, error) {
	return u.repo.GetByOrderID(orderID)
}

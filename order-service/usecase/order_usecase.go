package usecase

import (
	"context"
	"fmt"
	"order-service/domain"
	"order-service/repository"

	"strings"
	"time"

	pb "github.com/ap2/pb/paymentpb"
)

var allowedOrderStatuses = map[string]struct{}{
	"Pending":   {},
	"Paid":      {},
	"Failed":    {},
	"Cancelled": {},
}

type OrderUsecase struct {
	repo          *repository.OrderRepository
	paymentClient pb.PaymentServiceClient
	notifier      *domain.OrderNotifier
}

func NewOrderUsecase(repo *repository.OrderRepository, paymentClient pb.PaymentServiceClient, notifier *domain.OrderNotifier) *OrderUsecase {
	return &OrderUsecase{
		repo:          repo,
		paymentClient: paymentClient,
		notifier:      notifier,
	}
}

func (u *OrderUsecase) CreateOrder(req domain.CreateOrderRequest) (*domain.Order, error) {
	order := &domain.Order{
		Item:          req.Item,
		Quantity:      req.Quantity,
		Price:         req.Price,
		CustomerEmail: req.CustomerEmail,
		Status:        "Pending",
		CreatedAt:     time.Now(),
	}

	err := u.repo.Create(order)
	if err != nil {
		return nil, fmt.Errorf("could not create order: %w", err)
	}

	u.notifier.Publish(order.ID, order.Status)

	totalAmount := order.Price * int64(order.Quantity)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	paymentResp, err := u.paymentClient.ProcessPayment(ctx, &pb.PaymentRequest{
		OrderId:       order.ID,
		Amount:        totalAmount,
		Item:          order.Item,
		CustomerEmail: order.CustomerEmail,
	})
	if err != nil {
		return order, fmt.Errorf("payment service unavailable: %w", err)
	}

	if paymentResp.GetStatus() == "Authorized" {
		order.Status = "Paid"
	} else {
		order.Status = "Failed"
	}

	err = u.repo.UpdateStatus(order.ID, order.Status)
	if err != nil {
		return order, fmt.Errorf("could not update order status: %w", err)
	}

	u.notifier.Publish(order.ID, order.Status)

	return order, nil
}

func (u *OrderUsecase) GetOrder(id int64) (*domain.Order, error) {
	return u.repo.GetByID(id)
}

func (u *OrderUsecase) ListOrdersByStatus(status string) ([]domain.Order, error) {
	normalizedStatus := strings.TrimSpace(status)
	if normalizedStatus == "" {
		return nil, fmt.Errorf("status is required")
	}

	if _, ok := allowedOrderStatuses[normalizedStatus]; !ok {
		return nil, fmt.Errorf("invalid status")
	}

	return u.repo.ListByStatus(normalizedStatus)
}

func (u *OrderUsecase) CancelOrder(id int64) (*domain.Order, error) {
	order, err := u.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if order.Status != "Pending" {
		return nil, fmt.Errorf("cannot cancel order with status: %s", order.Status)
	}

	err = u.repo.UpdateStatus(id, "Cancelled")
	if err != nil {
		return nil, err
	}

	order.Status = "Cancelled"
	u.notifier.Publish(order.ID, order.Status)
	return order, nil
}

func (u *OrderUsecase) GetPaymentStats() (*domain.PaymentStats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	stats, err := u.paymentClient.GetPaymentStats(ctx, &pb.GetPaymentStatsRequest{})
	if err != nil {
		return nil, fmt.Errorf("payment service unavailable: %w", err)
	}

	return &domain.PaymentStats{
		TotalCount:      stats.GetTotalCount(),
		AuthorizedCount: stats.GetAuthorizedCount(),
		DeclinedCount:   stats.GetDeclinedCount(),
		TotalAmount:     stats.GetTotalAmount(),
	}, nil
}

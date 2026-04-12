package usecase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"order-service/domain"
	"order-service/repository"
	"strings"
	"time"
)

var allowedOrderStatuses = map[string]struct{}{
	"Pending":   {},
	"Paid":      {},
	"Failed":    {},
	"Cancelled": {},
}

type OrderUsecase struct {
	repo              *repository.OrderRepository
	paymentServiceURL string
	httpClient        *http.Client
}

func NewOrderUsecase(repo *repository.OrderRepository, paymentServiceURL string) *OrderUsecase {
	return &OrderUsecase{
		repo:              repo,
		paymentServiceURL: paymentServiceURL,
		
		httpClient: &http.Client{Timeout: 2 * time.Second},
	}
}

func (u *OrderUsecase) CreateOrder(req domain.CreateOrderRequest) (*domain.Order, error) {
	
	order := &domain.Order{
		Item:      req.Item,
		Quantity:  req.Quantity,
		Price:     req.Price,
		Status:    "Pending",
		CreatedAt: time.Now(),
	}

	err := u.repo.Create(order)
	if err != nil {
		return nil, fmt.Errorf("could not create order: %w", err)
	}

	totalAmount := order.Price * int64(order.Quantity)
	paymentReq := domain.PaymentRequest{
		OrderID: order.ID,
		Amount:  totalAmount,
		Item:    order.Item,
	}

	paymentStatus, err := u.callPaymentService(paymentReq)
	if err != nil {
		// payment service is down or something went wrong
		// we keep the order as Pending, caller should handle 503
		return order, fmt.Errorf("payment service unavailable: %w", err)
	}

	if paymentStatus == "Authorized" {
		order.Status = "Paid"
	} else {
		order.Status = "Failed"
	}

	err = u.repo.UpdateStatus(order.ID, order.Status)
	if err != nil {
		return order, fmt.Errorf("could not update order status: %w", err)
	}

	return order, nil
}

func (u *OrderUsecase) callPaymentService(req domain.PaymentRequest) (string, error) {
	
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal payment request: %w", err)
	}

	resp, err := u.httpClient.Post(
		u.paymentServiceURL+"/payments",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return "", fmt.Errorf("failed to call payment service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("payment service returned status %d", resp.StatusCode)
	}

	
	var paymentResp domain.PaymentResponse
	err = json.NewDecoder(resp.Body).Decode(&paymentResp)
	if err != nil {
		return "", fmt.Errorf("failed to decode payment response: %w", err)
	}

	return paymentResp.Status, nil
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
	return order, nil
}

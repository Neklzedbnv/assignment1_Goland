package grpc

import (
	"context"

	"payment-service/domain"
	"payment-service/usecase"

	pb "github.com/ap2/pb/paymentpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentGRPCServer struct {
	pb.UnimplementedPaymentServiceServer
	usecase *usecase.PaymentUsecase
}

func NewPaymentGRPCServer(uc *usecase.PaymentUsecase) *PaymentGRPCServer {
	return &PaymentGRPCServer{usecase: uc}
}

func (s *PaymentGRPCServer) ProcessPayment(ctx context.Context, req *pb.PaymentRequest) (*pb.PaymentResponse, error) {
	if req.GetOrderId() <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "order_id must be positive")
	}
	if req.GetAmount() <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "amount must be positive")
	}
	if req.GetItem() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "item must not be empty")
	}
	if req.GetCustomerEmail() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "customer_email must not be empty")
	}

	domainReq := domain.CreatePaymentRequest{
		OrderID:       req.GetOrderId(),
		Amount:        req.GetAmount(),
		Item:          req.GetItem(),
		CustomerEmail: req.GetCustomerEmail(),
	}

	payment, err := s.usecase.ProcessPayment(domainReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to process payment: %v", err)
	}

	return &pb.PaymentResponse{
		Id:        payment.ID,
		OrderId:   payment.OrderID,
		Status:    payment.Status,
		CreatedAt: timestamppb.New(payment.CreatedAt),
	}, nil
}

func (s *PaymentGRPCServer) GetPaymentStats(ctx context.Context, req *pb.GetPaymentStatsRequest) (*pb.PaymentStats, error) {
	stats, err := s.usecase.GetPaymentStats()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get payment stats: %v", err)
	}

	return &pb.PaymentStats{
		TotalCount:      stats.TotalCount,
		AuthorizedCount: stats.AuthorizedCount,
		DeclinedCount:   stats.DeclinedCount,
		TotalAmount:     stats.TotalAmount,
	}, nil
}

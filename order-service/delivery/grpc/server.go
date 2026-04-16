package grpc

import (
	"order-service/domain"
	"order-service/repository"

	pb "github.com/ap2/pb/orderpb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderGRPCServer struct {
	pb.UnimplementedOrderServiceServer
	notifier *domain.OrderNotifier
	repo     *repository.OrderRepository
}

func NewOrderGRPCServer(notifier *domain.OrderNotifier, repo *repository.OrderRepository) *OrderGRPCServer {
	return &OrderGRPCServer{
		notifier: notifier,
		repo:     repo,
	}
}

func (s *OrderGRPCServer) SubscribeToOrderUpdates(req *pb.OrderRequest, stream pb.OrderService_SubscribeToOrderUpdatesServer) error {
	if req.GetOrderId() <= 0 {
		return status.Errorf(codes.InvalidArgument, "order_id must be positive")
	}

	order, err := s.repo.GetByID(req.GetOrderId())
	if err != nil {
		return status.Errorf(codes.NotFound, "order not found: %v", err)
	}

	if err := stream.Send(&pb.OrderStatusUpdate{
		OrderId:   order.ID,
		Status:    order.Status,
		UpdatedAt: timestamppb.New(order.CreatedAt),
	}); err != nil {
		return err
	}

	ch := s.notifier.Subscribe(req.GetOrderId())
	defer s.notifier.Unsubscribe(req.GetOrderId(), ch)

	for {
		select {
		case <-stream.Context().Done():
			return nil
		case update, ok := <-ch:
			if !ok {
				return nil
			}
			if err := stream.Send(&pb.OrderStatusUpdate{
				OrderId:   update.OrderID,
				Status:    update.Status,
				UpdatedAt: timestamppb.Now(),
			}); err != nil {
				return err
			}
		}
	}
}

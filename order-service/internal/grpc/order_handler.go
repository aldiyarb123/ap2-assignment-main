package grpc

import (
	"time"

	pb "order-service/generated/order"
	"order-service/internal/repository"
)

type OrderHandler struct {
	pb.UnimplementedOrderServiceServer
	repo repository.OrderRepository
}

func NewOrderHandler(repo repository.OrderRepository) *OrderHandler {
	return &OrderHandler{repo: repo}
}

func (h *OrderHandler) SubscribeToOrderUpdates(
	req *pb.OrderRequest,
	stream pb.OrderService_SubscribeToOrderUpdatesServer,
) error {

	for {
		order, err := h.repo.GetByID(req.OrderId)
		if err != nil {
			return err
		}

		stream.Send(&pb.OrderStatusUpdate{
			OrderId: req.OrderId,
			Status:  order.Status,
		})

		time.Sleep(2 * time.Second)
	}
}

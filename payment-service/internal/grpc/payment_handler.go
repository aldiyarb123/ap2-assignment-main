package grpc

import (
	"context"
	"log"
	"time"

	pb "payment-service/generated/payment"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentHandler struct {
	pb.UnimplementedPaymentServiceServer
}

func NewPaymentHandler() *PaymentHandler {
	return &PaymentHandler{}
}

func (h *PaymentHandler) ProcessPayment(
	ctx context.Context,
	req *pb.PaymentRequest,
) (*pb.PaymentResponse, error) {

	if req.OrderId == "" {
		return nil, status.Errorf(codes.InvalidArgument, "order_id is required")
	}

	if req.Amount <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "amount must be greater than 0")
	}

	log.Printf("Processing payment for order %s, amount %.2f", req.OrderId, req.Amount)

	return &pb.PaymentResponse{
		Status:      "SUCCESS",
		ProcessedAt: timestamppb.New(time.Now()),
	}, nil
}

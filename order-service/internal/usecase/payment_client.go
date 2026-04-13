package usecase

import (
	"context"

	pb "order-service/generated/payment"

	"google.golang.org/grpc"
)

type PaymentClient struct {
	client pb.PaymentServiceClient
}

func NewPaymentClient(addr string) (*PaymentClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}

	client := pb.NewPaymentServiceClient(conn)

	return &PaymentClient{client: client}, nil
}

func (p *PaymentClient) ProcessPayment(orderID string, amount float64) (string, error) {
	resp, err := p.client.ProcessPayment(context.Background(), &pb.PaymentRequest{
		OrderId: orderID,
		Amount:  amount,
	})

	if err != nil {
		return "", err
	}

	return resp.Status, nil
}

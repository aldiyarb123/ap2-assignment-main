package main

import (
	"log"
	"net"

	grpcHandler "payment-service/internal/grpc"

	pb "payment-service/generated/payment"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	handler := grpcHandler.NewPaymentHandler()

	pb.RegisterPaymentServiceServer(grpcServer, handler)

	log.Println("gRPC Payment Service running on :50052")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

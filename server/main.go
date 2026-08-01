package main

import (
	"context"
	"grpc-echo/grpc-echo/pb"
	"log"
	"net"

	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedTextServiceServer
}

func (s *Server) Echo(ctx context.Context,
	req *pb.TextRequest) (*pb.TextResponse, error) {
	return &pb.TextResponse{
		Text: req.Text,
	}, nil
}

func main() {

	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterTextServiceServer(grpcServer, &Server{})

	log.Println("Server listening on :9000")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}

}

package main

import (
	"context"
	"grpc-echo/grpc-echo/pb"
	"log"
	"net"
	"strings"
	"unicode/utf8"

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

func (s *Server) Uppercase(ctx context.Context,
	req *pb.TextRequest) (*pb.TextResponse, error) {
	return &pb.TextResponse{
		Text: strings.ToUpper(req.Text),
	}, nil
}

func (s *Server) Reverse(ctx context.Context,
	req *pb.TextRequest) (*pb.TextResponse, error) {
	runes := []rune(req.Text)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return &pb.TextResponse{
		Text: string(runes),
	}, nil
}

func (s *Server) WordCount(ctx context.Context,
	req *pb.TextRequest) (*pb.CountResponse, error) {
	return &pb.CountResponse{
		Count: int32(len(strings.FieldsFunc(req.Text, func(r rune) bool {
			return utf8.RuneLen(r) > 0 && (r == ' ' || r == '\n' || r == '\t' || r == '\r')
		}))),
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

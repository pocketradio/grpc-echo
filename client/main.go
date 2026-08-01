package main

import (
	"context"
	"grpc-echo/grpc-echo/pb"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {

	conn, err := grpc.NewClient("localhost:9000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	client := pb.NewTextServiceClient(conn)

	resp, err := client.Uppercase(context.Background(), &pb.TextRequest{Text: "Hello there"})

	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Response: %s", resp.Text)

}

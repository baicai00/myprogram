package main

import (
	"context"
	"grpc-demo/pb/pb"
	"log"
	"math/rand"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	defer conn.Close()

	client := pb.NewGreeterClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	resp, err := client.SayHello(ctx, &pb.HelloRequest{Name: "gRPC learner"})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}

	log.Printf("Response: %s", resp.GetMessage())

	pong, err := client.Ping(ctx, &pb.PingReq{Id: rand.Uint32()})
	if err != nil {
		log.Fatalf("could not ping: %v", err)
	}
	log.Printf("Ping: %s", pong.GetMessage())
}

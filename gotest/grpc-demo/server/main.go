package main

import (
	"context"
	"grpc-demo/pb/pb"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	name := req.GetName()
	log.Printf("Received: %v", name)
	return &pb.HelloReply{Message: "hello, " + name}, nil
}

func (s *server) Ping(ctx context.Context, req *pb.PingReq) (*pb.PingRsp, error) {
	id := req.GetId()
	log.Printf("Received ping: %v", id)
	return &pb.PingRsp{Message: "pong:" + string(id)}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})

	log.Println("server listening on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

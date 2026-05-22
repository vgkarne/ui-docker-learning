package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"ui-docker-learning/backend/gen"

	"google.golang.org/grpc"
)

type server struct {
	gen.UnimplementedUserServiceServer
}

func (s *server) GetUser(ctx context.Context, req *gen.GetUserRequest) (*gen.GetUserResponse, error) {
	log.Println("GetUser called with ID:", req.Id)
	return &gen.GetUserResponse{
		User: &gen.User{
			Id:    1,
			Name:  "Vijaya",
			Email: "test@gmail.com",
		},
	}, nil

}

func startHTTPServer() {
	http.HandleFunc("/api/data", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"message": "Hello, World!"})
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func startGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("Failed to listen:", err)
	}
	grpcServer := grpc.NewServer()
	gen.RegisterUserServiceServer(grpcServer, &server{})
	log.Println("gRPC server started on port  50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal("Failed to serve", err)
	}
}

func main() {
	go startHTTPServer()
	startGRPCServer()
}

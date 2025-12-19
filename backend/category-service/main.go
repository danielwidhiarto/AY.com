package main

import (
	"category-service/db"
	pb "category-service/genproto/category"
	"log"
	"net"

	"google.golang.org/grpc"
)

type categoryServer struct {
	pb.UnimplementedCategoryServiceServer
	DB *db.DB
}

func main() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatalf("❌ Failed to listen: %v", err)
	}

	// Connect DB
	database, err := db.New()
	if err != nil {
		log.Fatalf("❌ Failed to connect to DB: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterCategoryServiceServer(grpcServer, &categoryServer{DB: database})

	log.Println("🚀 category-service gRPC server running on :50053")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ Failed to serve gRPC: %v", err)
	}
}

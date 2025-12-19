package main

import (
	"context"
	"log"
	"net"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"community-service/client"
	pb "community-service/genproto/community"
	"community-service/internal/handler"
	"community-service/internal/repository"
	"community-service/internal/service"

	"google.golang.org/grpc"
)

func main() {
	dbURL := "postgres://ay_user:ay_password@postgres:5432/ay_communities_db?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 1. Connect to PostgreSQL
	dbpool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer dbpool.Close()
	if err := dbpool.Ping(ctx); err != nil {
		log.Fatalf("❌ Cannot ping database: %v", err)
	}
	log.Println("✅ Connected to PostgreSQL for community-service")

	catConn, err := grpc.Dial("category-service:50053", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Failed to connect to category-service: %v", err)
	}
	defer catConn.Close()

	authConn, err := grpc.Dial("auth-service:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("❌ Failed to connect to auth-service: %v", err)
	}
	defer authConn.Close()

	repo := repository.NewCommunityRepo(dbpool)
	catClient := client.NewCategoryClient(catConn)
	authClient := client.NewAuthClient(authConn)
	svc := service.NewCommunityService(repo, catClient, authClient)
	h := &handler.CommunityHandler{Service: svc}

	// 5. Start gRPC server
	lis, err := net.Listen("tcp", ":50055")
	if err != nil {
		log.Fatalf("❌ Failed to listen on port 50055: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterCommunityServiceServer(grpcServer, h)

	log.Println("🚀 community-service gRPC server is running on port 50055")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ Failed to serve gRPC: %v", err)
	}
}

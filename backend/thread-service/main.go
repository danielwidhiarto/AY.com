package main

import (
	"context"
	"log"
	"net"
	"time"

	"thread-service/genproto/thread"
	"thread-service/internal/handler"
	"thread-service/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	dbURL := "postgres://ay_user:ay_password@postgres:5432/ay_thread_db?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbpool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer dbpool.Close()

	if err := dbpool.Ping(ctx); err != nil {
		log.Fatalf("❌ Cannot ping database: %v", err)
	}

	log.Println("✅ Connected to PostgreSQL for thread-service")

	repo := repository.NewThreadRepository(dbpool)
	handler := handler.NewThreadHandler(repo)

	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatalf("❌ Failed to listen on port 50054: %v", err)
	}

	grpcServer := grpc.NewServer()
	thread.RegisterThreadServiceServer(grpcServer, handler)

	log.Println("🚀 thread-service gRPC server is running on port 50054")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("❌ Failed to serve gRPC: %v", err)
	}
}

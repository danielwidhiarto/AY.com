package main

import (
	"chat-service/genproto/chat"
	"chat-service/internal/delivery"
	"chat-service/internal/event"
	"chat-service/internal/redis"
	"chat-service/internal/repository"
	"chat-service/internal/service"
	"context"
	"database/sql"
	"log"
	"net"
	"time"

	_ "github.com/lib/pq"
	"github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

func main() {
	redis.InitRedis()
	// Setup koneksi ke PostgreSQL
	dbURL := "postgres://ay_user:ay_password@postgres:5432/ay_chat_db?sslmode=disable"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to DB: %v", err)
	}

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("❌ Ping to DB failed: %v", err)
	}

	log.Println("✅ Connected to PostgreSQL (ay_chat_db)")

	// Setup koneksi ke RabbitMQ
	rabbitConn, err := amqp091.Dial("amqp://guest:guest@rabbitmq:5672/")
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitConn.Close()

	publisher, err := event.NewPublisher(rabbitConn)
	if err != nil {
		log.Fatalf("❌ Failed to init RabbitMQ publisher: %v", err)
	}

	log.Println("✅ Connected to RabbitMQ")

	// Init repo, service, handler
	repo := repository.NewChatRepository(db)
	svc := service.NewChatService(repo, publisher)
	handler := delivery.NewChatHandler(svc)

	// Start gRPC server
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	chat.RegisterChatServiceServer(grpcServer, handler)

	log.Println("🚀 Chat Service gRPC running on port 50052...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

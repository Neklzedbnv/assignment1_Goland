package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	deliveryGrpc "order-service/delivery/grpc"
	deliveryHttp "order-service/delivery/http"
	"order-service/domain"
	"order-service/interceptor"
	"order-service/repository"
	"order-service/usecase"

	pbOrder "github.com/ap2/pb/orderpb"
	pbPayment "github.com/ap2/pb/paymentpb"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	_ = godotenv.Load()

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "orders_db")
	serverPort := getEnv("SERVER_PORT", "8080")
	grpcPort := getEnv("GRPC_PORT", "50052")
	paymentAddr := getEnv("PAYMENT_SERVICE_ADDR", "localhost:50051")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Connected to database successfully")

	// Connect to Payment Service via gRPC
	paymentConn, err := grpc.NewClient(paymentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(interceptor.UnaryClientLoggingInterceptor),
	)
	if err != nil {
		log.Fatalf("Failed to connect to payment service: %v", err)
	}
	defer paymentConn.Close()

	paymentClient := pbPayment.NewPaymentServiceClient(paymentConn)

	notifier := domain.NewOrderNotifier()
	repo := repository.NewOrderRepository(db)
	uc := usecase.NewOrderUsecase(repo, paymentClient, notifier)

	// REST server (Gin)
	httpHandler := deliveryHttp.NewOrderHandler(uc)
	r := gin.Default()
	httpHandler.RegisterRoutes(r)

	// gRPC server for streaming
	grpcHandler := deliveryGrpc.NewOrderGRPCServer(notifier, repo)
	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.UnaryLoggingInterceptor),
		grpc.StreamInterceptor(interceptor.StreamLoggingInterceptor),
	)
	pbOrder.RegisterOrderServiceServer(grpcServer, grpcHandler)

	go func() {
		log.Printf("Order Service gRPC server starting on port %s", grpcPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	log.Printf("Order Service REST server starting on port %s", serverPort)
	if err := r.Run(":" + serverPort); err != nil {
		log.Fatalf("Failed to start REST server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

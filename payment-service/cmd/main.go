package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	deliveryGrpc "payment-service/delivery/grpc"
	"payment-service/interceptor"
	"payment-service/repository"
	"payment-service/usecase"

	pb "github.com/ap2/pb/paymentpb"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
)

func main() {
	_ = godotenv.Load()

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "payments_db")
	grpcPort := getEnv("GRPC_PORT", "50051")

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

	repo := repository.NewPaymentRepository(db)
	uc := usecase.NewPaymentUsecase(repo)
	grpcHandler := deliveryGrpc.NewPaymentGRPCServer(uc)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.UnaryLoggingInterceptor),
	)
	pb.RegisterPaymentServiceServer(s, grpcHandler)

	log.Printf("Payment Service gRPC server starting on port %s", grpcPort)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

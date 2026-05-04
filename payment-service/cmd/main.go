package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"

	deliveryGrpc "payment-service/delivery/grpc"
	"payment-service/infrastructure/messaging"
	"payment-service/interceptor"
	"payment-service/repository"
	"payment-service/usecase"
	"syscall"
	"time"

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
	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	exchangeName := getEnv("RABBITMQ_EXCHANGE", "payments.events")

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

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	publisher, err := connectPublisherWithRetry(rabbitURL, exchangeName, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer func() {
		if err := publisher.Close(); err != nil {
			log.Printf("Error closing RabbitMQ publisher: %v", err)
		}
	}()

	repo := repository.NewPaymentRepository(db)
	uc := usecase.NewPaymentUsecase(repo, publisher)
	grpcHandler := deliveryGrpc.NewPaymentGRPCServer(uc)

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer(
		grpc.UnaryInterceptor(interceptor.UnaryLoggingInterceptor),
	)
	pb.RegisterPaymentServiceServer(s, grpcHandler)

	go func() {
		log.Printf("Payment Service gRPC server starting on port %s", grpcPort)
		if err := s.Serve(lis); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	log.Println("Shutting down payment service")
	s.GracefulStop()
	if err := lis.Close(); err != nil {
		log.Printf("Error closing listener: %v", err)
	}
}

func runMigrations(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS payments (
		id SERIAL PRIMARY KEY,
		order_id BIGINT NOT NULL,
		amount BIGINT NOT NULL,
		customer_email VARCHAR(255) NOT NULL,
		status VARCHAR(50) NOT NULL,
		created_at TIMESTAMP NOT NULL DEFAULT NOW()
	);`

	if _, err := db.Exec(query); err != nil {
		return err
	}

	if _, err := db.Exec(`ALTER TABLE payments ADD COLUMN IF NOT EXISTS customer_email VARCHAR(255) NOT NULL DEFAULT ''`); err != nil {
		return err
	}

	return nil
}

func connectPublisherWithRetry(url, exchange string, maxAttempts int, delay time.Duration) (*messaging.RabbitMQPublisher, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		publisher, err := messaging.NewRabbitMQPublisher(url, exchange)
		if err == nil {
			return publisher, nil
		}

		lastErr = err
		log.Printf("RabbitMQ connection attempt %d/%d failed: %v", attempt, maxAttempts, err)
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("rabbitmq retries exhausted: %w", lastErr)
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"

	deliveryGrpc "order-service/delivery/grpc"
	deliveryHttp "order-service/delivery/http"
	"order-service/domain"
	"order-service/interceptor"
	"order-service/repository"
	"order-service/usecase"

	pbOrder "github.com/ap2/pb/orderpb"
	pbPayment "github.com/ap2/pb/paymentpb"

	"syscall"
	"time"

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

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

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

	httpHandler := deliveryHttp.NewOrderHandler(uc)
	r := gin.Default()
	httpHandler.RegisterRoutes(r)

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
		if err := grpcServer.Serve(lis); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	httpServerErr := make(chan error, 1)
	httpServer := &http.Server{
		Addr:    ":" + serverPort,
		Handler: r,
	}
	go func() {
		log.Printf("Order Service REST server starting on port %s", serverPort)
		httpServerErr <- httpServer.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("Received signal: %s", sig)
	case err := <-httpServerErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("REST server stopped with error: %v", err)
		}
	}

	log.Println("Shutting down order service")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Error shutting down REST server: %v", err)
	}
	grpcServer.GracefulStop()
	if err := lis.Close(); err != nil {
		log.Printf("Error closing gRPC listener: %v", err)
	}
}

func runMigrations(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id SERIAL PRIMARY KEY,
		item VARCHAR(255) NOT NULL,
		quantity INTEGER NOT NULL,
		price BIGINT NOT NULL,
		customer_email VARCHAR(255) NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'Pending',
		created_at TIMESTAMP NOT NULL DEFAULT NOW()
	);`

	if _, err := db.Exec(query); err != nil {
		return err
	}

	if _, err := db.Exec(`ALTER TABLE orders ADD COLUMN IF NOT EXISTS customer_email VARCHAR(255) NOT NULL DEFAULT ''`); err != nil {
		return err
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

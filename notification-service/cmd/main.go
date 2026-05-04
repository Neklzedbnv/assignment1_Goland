package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"notification-service/infrastructure/messaging"
	"notification-service/repository"
	"notification-service/usecase"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	_ = godotenv.Load()

	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "")
	dbName := getEnv("DB_NAME", "notifications_db")
	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	exchangeName := getEnv("RABBITMQ_EXCHANGE", "payments.events")
	queueName := getEnv("RABBITMQ_QUEUE", "payment.completed")
	dlqName := getEnv("RABBITMQ_DLQ", "payment.completed.dlq")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("connected to notification database")

	if err := runMigrations(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	consumer, err := connectConsumerWithRetry(rabbitURL, exchangeName, queueName, dlqName, 3, 10, 2*time.Second)
	if err != nil {
		log.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer func() {
		if err := consumer.Close(); err != nil {
			log.Printf("error closing rabbitmq consumer: %v", err)
		}
	}()

	repo := repository.NewNotificationRepository(db)
	uc := usecase.NewNotificationUsecase(repo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	consumerErr := make(chan error, 1)
	go func() {
		log.Printf("notification consumer started queue=%s", queueName)
		consumerErr <- consumer.Consume(ctx, uc.HandlePaymentCompleted)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Printf("received signal: %s", sig)
	case err := <-consumerErr:
		if err != nil {
			log.Printf("consumer stopped: %v", err)
		}
	}

	log.Println("shutting down notification service")
	cancel()
}

func runMigrations(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS processed_messages (
			message_id VARCHAR(100) PRIMARY KEY,
			processed_at TIMESTAMP NOT NULL DEFAULT NOW()
		);`,
		`CREATE TABLE IF NOT EXISTS notifications (
			id SERIAL PRIMARY KEY,
			order_id BIGINT NOT NULL,
			customer_email VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL,
			amount BIGINT NOT NULL,
			message_id VARCHAR(100) NOT NULL UNIQUE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		);`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func connectConsumerWithRetry(url, exchange, queue, dlq string, maxRetries int, maxAttempts int, delay time.Duration) (*messaging.RabbitMQConsumer, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		consumer, err := messaging.NewRabbitMQConsumer(url, exchange, queue, dlq, maxRetries)
		if err == nil {
			return consumer, nil
		}

		lastErr = err
		log.Printf("rabbitmq connection attempt %d/%d failed: %v", attempt, maxAttempts, err)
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

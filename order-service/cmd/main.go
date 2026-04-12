package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"order-service/repository"
	httpTransport "order-service/transport/http"
	"order-service/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "26120331de")
	dbName := getEnv("DB_NAME", "orders_db")
	paymentURL := getEnv("PAYMENT_SERVICE_URL", "http://localhost:8081")
	serverPort := getEnv("SERVER_PORT", "8080")

	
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

	
	repo := repository.NewOrderRepository(db)
	uc := usecase.NewOrderUsecase(repo, paymentURL)
	handler := httpTransport.NewOrderHandler(uc)

	
	r := gin.Default()
	handler.RegisterRoutes(r)

	
	log.Printf("Order Service starting on port %s", serverPort)
	if err := r.Run(":" + serverPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

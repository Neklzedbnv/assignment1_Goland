package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"payment-service/repository"
	httpTransport "payment-service/transport/http"
	"payment-service/usecase"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "26120331de")
	dbName := getEnv("DB_NAME", "payments_db")
	serverPort := getEnv("SERVER_PORT", "8081")

	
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
	handler := httpTransport.NewPaymentHandler(uc)

	
	r := gin.Default()
	handler.RegisterRoutes(r)

	
	log.Printf("Payment Service starting on port %s", serverPort)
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

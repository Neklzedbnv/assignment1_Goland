# AP2 Assignment 1 - Microservices in Go

**Student:** Abzal Bakhtiyarov

## About

This project has two microservices built with Go and Gin framework:

- **Order Service** (port 8080) - manages orders
- **Payment Service** (port 8081) - processes payments

They communicate via REST. Each service has its own PostgreSQL database.

## Project Structure

```
order-service/
├── cmd/main.go                  # entry point, dependency injection
├── domain/order.go              # models/entities
├── usecase/order_usecase.go     # business logic
├── repository/order_repository.go  # database queries
├── transport/http/handler.go    # HTTP handlers (Gin)
└── migrations/001_create_orders.sql

payment-service/
├── cmd/main.go
├── domain/payment.go
├── usecase/payment_usecase.go
├── repository/payment_repository.go
├── transport/http/handler.go
└── migrations/001_create_payments.sql
```

## How to Run

### 1. Set up databases

Make sure PostgreSQL is running. Then create two databases:

```sql
CREATE DATABASE orders_db;
CREATE DATABASE payments_db;
```

Run the migrations:

```bash
psql -U postgres -d orders_db -f order-service/migrations/001_create_orders.sql
psql -U postgres -d payments_db -f payment-service/migrations/001_create_payments.sql
```

### 2. Start Payment Service (first!)

```bash
cd payment-service
go run cmd/main.go
```

### 3. Start Order Service

```bash
cd order-service
go run cmd/main.go
```

## API Endpoints

### Order Service (localhost:8080)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /orders | Create a new order |
| GET | /orders?status=Pending | List orders by status |
| GET | /orders/:id | Get order by ID |
| PATCH | /orders/:id/cancel | Cancel order (only if Pending) |

### Payment Service (localhost:8081)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /payments | Process payment |
| GET | /payments/:order_id | Get payment by order ID |

## Testing with curl

**Create an order (will be Paid, amount <= 100000):**
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"item": "Laptop", "quantity": 1, "price": 50000}'
```

**Create an order (will be Failed, amount > 100000):**
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"item": "Car", "quantity": 1, "price": 200000}'
```

**Get an order:**
```bash
curl http://localhost:8080/orders/1
```

**List orders by status:**
```bash
curl "http://localhost:8080/orders?status=Pending"
```

**Cancel an order:**
```bash
curl -X PATCH http://localhost:8080/orders/1/cancel
```

**Get payment by order ID:**
```bash
curl http://localhost:8081/payments/1
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | Database host |
| DB_PORT | 5432 | Database port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | orders_db / payments_db | Database name |
| SERVER_PORT | 8080 / 8081 | Server port |
| PAYMENT_SERVICE_URL | http://localhost:8081 | Payment service URL (order service only) |

## Key Design Decisions

- Using `int64` for money instead of float (avoids rounding errors)
- 2 second HTTP timeout when calling Payment Service
- If Payment Service is down, Order Service returns 503
- Payments with amount > 100000 are automatically declined
- Orders can only be cancelled if status is "Pending"
- Clean Architecture: domain → usecase → repository → transport

## Tech Stack

- Go 1.21+
- Gin (HTTP framework)
- PostgreSQL
- lib/pq (PostgreSQL driver)

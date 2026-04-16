# AP2 Assignment 2 — REST to gRPC Migration

**Student:** Abzal Bakhtiyarov (Se-2410)

## About

Microservices system migrated from REST to **gRPC** using **Contract-First** approach and **Clean Architecture**.

## Repositories

- **Proto Repository (source .proto files):** [github.com/Neklzedbnv/assignment1_Goland](https://github.com/Neklzedbnv/assignment1_Goland) (branch `grpc-migration`, folder `proto/`)
- **Generated Code Repository (.pb.go):** [github.com/Neklzedbnv/assignment1_Goland](https://github.com/Neklzedbnv/assignment1_Goland) (branch `grpc-migration`, folder `pb/`)

## Services

- **Order Service** — REST API (Gin, port 8080) + gRPC streaming server (port 50052)
- **Payment Service** — pure gRPC server (port 50051)

Inter-service communication: **Order → Payment via gRPC** (replaced the old REST call).

## Architecture Diagram

```
┌─────────────┐         gRPC (ProcessPayment)        ┌──────────────────┐
│             │ ──────────────────────────────────────>│                  │
│   Order     │          :50051                       │  Payment         │
│   Service   │                                       │  Service         │
│             │  REST API (:8080)                      │                  │
│  ┌────────┐ │  POST /orders                         │  ┌────────────┐  │
│  │  Gin   │ │  GET  /orders/:id                     │  │ gRPC Server│  │
│  └────────┘ │  GET  /orders?status=                  │  └────────────┘  │
│             │  PATCH /orders/:id/cancel              │                  │
│  ┌────────┐ │                                       │  ┌────────────┐  │
│  │ gRPC   │ │  Server-side streaming (:50052)       │  │  usecase   │  │
│  │ Stream │ │  SubscribeToOrderUpdates              │  └────────────┘  │
│  └────────┘ │                                       │                  │
└─────────────┘                                       └──────────────────┘
       │                                                       │
       ▼                                                       ▼
  ┌──────────┐                                          ┌──────────┐
  │orders_db │                                          │payments_db│
  └──────────┘                                          └──────────┘
```

## Project Structure (Contract-First)

```
/
├── go.work                        # Go workspace for local module resolution
├── proto/                         # Single source of truth for all .proto files
│   ├── payment.proto
│   └── order.proto
├── pb/                            # Shared generated Go code (own Go module)
│   ├── go.mod
│   ├── orderpb/
│   │   ├── order.pb.go
│   │   └── order_grpc.pb.go
│   └── paymentpb/
│       ├── payment.pb.go
│       └── payment_grpc.pb.go
├── order-service/
│   ├── .env
│   ├── cmd/main.go                # Entry point: Gin + gRPC servers, gRPC Payment client
│   ├── delivery/
│   │   ├── grpc/server.go         # SubscribeToOrderUpdates (streaming)
│   │   └── http/handler.go        # Gin REST handlers
│   ├── domain/
│   │   ├── order.go               # Entities
│   │   └── notifier.go            # Pub/Sub for real-time order status changes
│   ├── interceptor/logging.go     # Unary, Stream, Client logging interceptors
│   ├── repository/order_repository.go
│   ├── usecase/order_usecase.go   # Business logic (unchanged from Assignment 1)
│   └── migrations/
├── payment-service/
│   ├── .env
│   ├── cmd/main.go                # Entry point: gRPC server
│   ├── delivery/grpc/server.go    # ProcessPayment gRPC handler
│   ├── domain/payment.go
│   ├── interceptor/logging.go     # Unary logging interceptor
│   ├── repository/payment_repository.go
│   ├── usecase/payment_usecase.go # Business logic (unchanged from Assignment 1)
│   └── migrations/
```

## Proto Definitions

### payment.proto

```protobuf
service PaymentService {
  rpc ProcessPayment(PaymentRequest) returns (PaymentResponse);
}
```

### order.proto

```protobuf
service OrderService {
  rpc SubscribeToOrderUpdates(OrderRequest) returns (stream OrderStatusUpdate);
}
```

## Protobuf Code Generation

Requires `protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`.

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Generate shared pb code from project root:

```bash
protoc --proto_path=proto \
  --go_out=. --go-grpc_out=. \
  --go_opt=module=github.com/ap2 \
  --go-grpc_opt=module=github.com/ap2 \
  proto/payment.proto proto/order.proto
```

Generated files go into `pb/paymentpb/` and `pb/orderpb/`.

## How to Run

### 1. Set up databases

```sql
CREATE DATABASE orders_db;
CREATE DATABASE payments_db;
```

```bash
psql -U postgres -d orders_db -f order-service/migrations/001_create_orders.sql
psql -U postgres -d payments_db -f payment-service/migrations/001_create_payments.sql
```

### 2. Start Payment Service (gRPC on :50051)

```bash
cd payment-service
go run cmd/main.go
```

### 3. Start Order Service (REST on :8080, gRPC streaming on :50052)

```bash
cd order-service
go run cmd/main.go
```

## API Endpoints

### Order Service — REST (localhost:8080)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | /orders | Create order (calls Payment via gRPC) |
| GET | /orders?status=Pending | List orders by status |
| GET | /orders/:id | Get order by ID |
| PATCH | /orders/:id/cancel | Cancel order (only if Pending) |

### Order Service — gRPC Streaming (localhost:50052)

| RPC | Description |
|-----|-------------|
| `SubscribeToOrderUpdates(OrderRequest)` → `stream OrderStatusUpdate` | Real-time order status updates |

### Payment Service — gRPC (localhost:50051)

| RPC | Description |
|-----|-------------|
| `ProcessPayment(PaymentRequest)` → `PaymentResponse` | Process payment for order |

## Testing

### Create an order (REST → triggers gRPC to Payment Service)

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"item": "Laptop", "quantity": 1, "price": 50000}'
```

### Subscribe to order updates (gRPC streaming via grpcurl)

```bash
grpcurl -plaintext -d '{"order_id": 1}' \
  localhost:50052 order.OrderService/SubscribeToOrderUpdates
```

### Test payment directly (gRPC via grpcurl)

```bash
grpcurl -plaintext -d '{"order_id": 1, "amount": 50000, "item": "Laptop"}' \
  localhost:50051 payment.PaymentService/ProcessPayment
```

### Other REST endpoints

```bash
curl http://localhost:8080/orders/1
curl "http://localhost:8080/orders?status=Paid"
curl -X PATCH http://localhost:8080/orders/1/cancel
```

## Environment Variables

### Order Service (.env)

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | Database host |
| DB_PORT | 5432 | Database port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | 26120331de | Database password |
| DB_NAME | orders_db | Database name |
| SERVER_PORT | 8080 | REST server port |
| GRPC_PORT | 50052 | gRPC streaming server port |
| PAYMENT_SERVICE_ADDR | localhost:50051 | Payment Service gRPC address |

### Payment Service (.env)

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | Database host |
| DB_PORT | 5432 | Database port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | 26120331de | Database password |
| DB_NAME | payments_db | Database name |
| GRPC_PORT | 50051 | gRPC server port |

## Key Design Decisions

- **Contract-First**: all `.proto` files in `/proto/`, generated code in shared `/pb/` module
- **gRPC replaces REST** for inter-service calls (Order → Payment)
- **Server-side streaming** for real-time order status updates — no `time.Sleep`, driven by actual DB changes via `OrderNotifier` pub/sub
- **Clean Architecture preserved**: domain → usecase → delivery (no business logic in handlers)
- **Interceptors** log method name + duration for every gRPC call (server, stream, client)
- `int64` for money (avoids floating point errors)
- Payments with amount > 100000 are automatically declined
- gRPC error handling with proper `status.Errorf` and `codes` (InvalidArgument, NotFound, Internal)

## Tech Stack

- Go 1.25
- gRPC + Protocol Buffers (proto3)
- Gin (REST framework for Order Service)
- PostgreSQL + lib/pq
- `go.work` for multi-module workspace

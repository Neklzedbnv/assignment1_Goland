# Event-Driven Microservices with Go, RabbitMQ, and Docker

This project implements an event-driven architecture (EDA) with three microservices:

- Order Service
- Payment Service (event producer)
- Notification Service (event consumer)

Core stack:

- Go (clean architecture style layers)
- RabbitMQ (broker)
- PostgreSQL (one DB service with multiple databases)
- Docker Compose

## Architecture

### Services

- Order Service
  - Exposes REST API for orders.
  - Calls Payment Service via gRPC to authorize payment.
  - Stores orders in `orders_db`.

- Payment Service
  - Exposes gRPC API to process payment.
  - Persists payments in `payments_db`.
  - Publishes `payment.completed` event to RabbitMQ after successful payment (`Authorized`).

- Notification Service
  - Subscribes to RabbitMQ queue `payment.completed`.
  - Implements manual ACK/NACK and idempotency.
  - Stores processed message IDs and notification logs in `notifications_db`.

### Event Flow (Producer -> Broker -> Consumer)

1. Client creates order via Order Service REST API.
2. Order Service calls Payment Service gRPC `ProcessPayment`.
3. Payment Service stores payment.
4. If payment is `Authorized`, Payment Service publishes JSON event to RabbitMQ with persistent delivery mode.
5. Notification Service consumes from durable queue `payment.completed` with auto-ack disabled.
6. Notification Service validates and processes event once (idempotent).
7. Notification Service ACKs only after successful processing.

## Diagram

```text
                gRPC
+---------+   ProcessPayment   +-----------+
|  Order  | -----------------> |  Payment  |
| Service |                    | Service   |
+----+----+                    +-----+-----+
     |                               |
     | REST                          | Publish persistent event
     |                               v
     |                       +---------------+
     |                       |   RabbitMQ    |
     |                       | exchange:     |
     |                       | payments.events
     |                       +-------+-------+
     |                               |
     |                      route: payment.completed
     |                               v
     |                        +------+------+
     +----------------------> | Notification |
                              |   Service    |
                              +------+------+
                                     |
                                     v
                             notifications_db

orders_db <--- Order Service
payments_db <--- Payment Service
```

## Reliability and ACK Logic

At-least-once delivery is guaranteed by broker + consumer behavior:

- Durable exchange and queues:
  - Exchange: `payments.events` (durable)
  - Main queue: `payment.completed` (durable)
  - DLQ: `payment.completed.dlq` (durable)
- Persistent messages:
  - Producer sets RabbitMQ `DeliveryMode = Persistent`.
- Manual acknowledgments:
  - Consumer is started with `autoAck = false`.
  - `Ack()` is called only after processing logic succeeds.
  - On failures, message is re-published with retry metadata and original message is ACKed only after successful re-publish.
  - If re-publish fails, consumer NACKs with requeue.

This means messages are not lost when consumer is offline; RabbitMQ keeps them in durable queues and delivers later.

## Idempotency Strategy

Each event includes `message_id`.

Notification Service uses table `processed_messages`:

- Tries `INSERT INTO processed_messages(message_id) ... ON CONFLICT DO NOTHING`.
- If insert succeeds: message is first-time, continue processing and write notification record.
- If insert does nothing: duplicate detected, skip business processing and ACK safely.

This prevents duplicate processing under retries and redeliveries.

## Event Payload

All produced events contain:

- `order_id`
- `amount`
- `customer_email`
- `status`
- `message_id`

JSON example:

```json
{
  "order_id": 101,
  "amount": 50000,
  "customer_email": "alice@example.com",
  "status": "Authorized",
  "message_id": "c2e4017a-d813-4d28-a796-c890c53f2663"
}
```

## Project Structure

```text
.
├── docker-compose.yml
├── docker/
│   └── postgres/
│       └── 001_init_databases.sql
├── order-service/
│   ├── cmd/main.go
│   ├── delivery/
│   ├── domain/
│   ├── repository/
│   ├── usecase/
│   ├── migrations/
│   └── Dockerfile
├── payment-service/
│   ├── cmd/main.go
│   ├── delivery/
│   ├── domain/
│   ├── infrastructure/messaging/
│   ├── repository/
│   ├── usecase/
│   ├── migrations/
│   └── Dockerfile
├── notification-service/
│   ├── cmd/main.go
│   ├── domain/
│   ├── infrastructure/messaging/
│   ├── repository/
│   ├── usecase/
│   ├── migrations/
│   └── Dockerfile
├── proto/
└── pb/
```

## Run with Docker Compose

From repository root:

```bash
docker compose up --build
```

This starts:

- PostgreSQL
- RabbitMQ
- Payment Service
- Order Service
- Notification Service

RabbitMQ management UI:

- http://localhost:15672
- user: `guest`
- pass: `guest`

## Quick Verification

1. Start stack:

```bash
docker compose up --build
```

2. Create order:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "item": "Laptop",
    "quantity": 1,
    "price": 50000,
    "customer_email": "alice@example.com"
  }'
```

3. Observe logs in `notification-service` container:
   - Successful processing log with `message_id`.
   - If a duplicate is sent, duplicate is ignored and ACKed.

## Graceful Shutdown

All services handle `SIGINT`/`SIGTERM` and close resources cleanly:

- gRPC/HTTP servers are gracefully stopped.
- RabbitMQ channels and connections are closed.
- Database connections are closed.

## Notes

- Payment -> Notification communication is broker-only (RabbitMQ), no direct HTTP/gRPC.
- Delivery semantics are at-least-once.
- Bonus behavior implemented: retry with counter and Dead Letter Queue (`payment.completed.dlq`) after max attempts.

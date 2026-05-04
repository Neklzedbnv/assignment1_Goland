FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY pb ./pb
COPY order-service/go.mod order-service/go.sum ./order-service/

WORKDIR /app/order-service
RUN go mod download

WORKDIR /app
COPY order-service ./order-service

WORKDIR /app/order-service
RUN go build -o /bin/order-service ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /bin/order-service /app/order-service

EXPOSE 8080 50052
ENTRYPOINT ["/app/order-service"]

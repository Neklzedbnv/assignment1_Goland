FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY pb ./pb
COPY payment-service/go.mod payment-service/go.sum ./payment-service/

WORKDIR /app/payment-service
RUN go mod download

WORKDIR /app
COPY payment-service ./payment-service

WORKDIR /app/payment-service
RUN go build -o /bin/payment-service ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /bin/payment-service /app/payment-service

EXPOSE 50051
ENTRYPOINT ["/app/payment-service"]
FROM golang:1.25.5-alpine AS builder
WORKDIR /app

COPY go.work go.work.sum ./
COPY pb ./pb
COPY payment-service ./payment-service

WORKDIR /app/payment-service
RUN go mod download
RUN go build -o /bin/payment-service ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /bin/payment-service /app/payment-service

EXPOSE 50051
ENTRYPOINT ["/app/payment-service"]

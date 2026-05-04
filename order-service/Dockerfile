FROM golang:1.25.5-alpine AS builder
WORKDIR /app

COPY go.work go.work.sum ./
COPY pb ./pb
COPY order-service ./order-service

WORKDIR /app/order-service
RUN go mod download
RUN go build -o /bin/order-service ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /bin/order-service /app/order-service

EXPOSE 8080 50052
ENTRYPOINT ["/app/order-service"]

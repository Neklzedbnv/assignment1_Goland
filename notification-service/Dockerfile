FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY notification-service ./notification-service

WORKDIR /app/notification-service
RUN go mod download
RUN go build -o /bin/notification-service ./cmd/main.go

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /bin/notification-service /app/notification-service

ENTRYPOINT ["/app/notification-service"]

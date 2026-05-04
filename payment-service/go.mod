module payment-service

go 1.25.5

require (
	github.com/ap2/pb v0.0.0
	github.com/google/uuid v1.6.0
	github.com/joho/godotenv v1.5.1
	github.com/lib/pq v1.12.0
	github.com/rabbitmq/amqp091-go v1.10.0
	google.golang.org/grpc v1.72.0
	google.golang.org/protobuf v1.36.10
)

replace github.com/ap2/pb => ../pb

require (
	golang.org/x/net v0.51.0 // indirect
	golang.org/x/sys v0.41.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250218202821-56aae31c358a // indirect
)

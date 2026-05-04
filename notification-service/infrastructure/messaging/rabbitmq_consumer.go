package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"notification-service/domain"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQConsumer struct {
	conn        *amqp.Connection
	channel     *amqp.Channel
	exchange    string
	queue       string
	dlqQueue    string
	maxRetries  int
	consumerTag string
	routingKey  string
	dlqRouteKey string
}

func NewRabbitMQConsumer(url, exchange, queue, dlqQueue string, maxRetries int) (*RabbitMQConsumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to rabbitmq: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("failed to open rabbitmq channel: %w", err)
	}

	consumer := &RabbitMQConsumer{
		conn:        conn,
		channel:     channel,
		exchange:    exchange,
		queue:       queue,
		dlqQueue:    dlqQueue,
		maxRetries:  maxRetries,
		consumerTag: "notification-consumer",
		routingKey:  "payment.completed",
		dlqRouteKey: "payment.completed.dlq",
	}

	if err := consumer.setup(); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, err
	}

	return consumer, nil
}

func (c *RabbitMQConsumer) setup() error {
	if err := c.channel.ExchangeDeclare(c.exchange, "topic", true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	if _, err := c.channel.QueueDeclare(c.queue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := c.channel.QueueBind(c.queue, c.routingKey, c.exchange, false, nil); err != nil {
		return fmt.Errorf("failed to bind payment queue: %w", err)
	}

	if _, err := c.channel.QueueDeclare(c.dlqQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("failed to declare dlq queue: %w", err)
	}

	if err := c.channel.QueueBind(c.dlqQueue, c.dlqRouteKey, c.exchange, false, nil); err != nil {
		return fmt.Errorf("failed to bind dlq queue: %w", err)
	}

	if err := c.channel.Qos(1, 0, false); err != nil {
		return fmt.Errorf("failed to configure qos: %w", err)
	}

	return nil
}

func (c *RabbitMQConsumer) Consume(ctx context.Context, handler func(event domain.PaymentCompletedEvent) (bool, error)) error {
	// autoAck=false enforces manual ACK after successful processing.
	deliveries, err := c.channel.Consume(c.queue, c.consumerTag, false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("failed to start consumer: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("delivery channel closed")
			}

			event, err := parseEvent(msg)
			if err != nil {
				log.Printf("invalid message format: %v", err)
				_ = c.handleFailure(msg)
				continue
			}

			// Handler performs idempotency check using message_id before any side-effects.
			isDuplicate, err := handler(event)
			if err != nil {
				log.Printf("failed processing message_id=%s: %v", event.MessageID, err)
				_ = c.handleFailure(msg)
				continue
			}

			if isDuplicate {
				log.Printf("duplicate message ignored message_id=%s", event.MessageID)
			} else {
				log.Printf("notification processed for order=%d email=%s message_id=%s", event.OrderID, event.CustomerEmail, event.MessageID)
			}

			// ACK only after successful processing (or safe duplicate detection).
			if err := msg.Ack(false); err != nil {
				log.Printf("ack failed for message_id=%s: %v", event.MessageID, err)
			}
		}
	}
}

func parseEvent(msg amqp.Delivery) (domain.PaymentCompletedEvent, error) {
	var event domain.PaymentCompletedEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		return event, err
	}
	if event.MessageID == "" {
		event.MessageID = msg.MessageId
	}
	if event.MessageID == "" {
		return event, fmt.Errorf("missing message_id")
	}
	return event, nil
}

func (c *RabbitMQConsumer) handleFailure(msg amqp.Delivery) error {
	retryCount := 0
	if rawRetry, ok := msg.Headers["x-retry-count"]; ok {
		switch v := rawRetry.(type) {
		case int32:
			retryCount = int(v)
		case int64:
			retryCount = int(v)
		case int:
			retryCount = v
		}
	}

	nextRoute := c.routingKey
	if retryCount >= c.maxRetries {
		nextRoute = c.dlqRouteKey
	}

	headers := msg.Headers
	if headers == nil {
		headers = amqp.Table{}
	}
	headers["x-retry-count"] = int32(retryCount + 1)

	err := c.channel.PublishWithContext(
		context.Background(),
		c.exchange,
		nextRoute,
		false,
		false,
		amqp.Publishing{
			ContentType:  msg.ContentType,
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now().UTC(),
			Type:         msg.Type,
			MessageId:    msg.MessageId,
			Headers:      headers,
			Body:         msg.Body,
		},
	)
	if err != nil {
		if nackErr := msg.Nack(false, true); nackErr != nil {
			return fmt.Errorf("publish failed: %v and nack failed: %w", err, nackErr)
		}
		return fmt.Errorf("failed to republish failed message: %w", err)
	}

	if err := msg.Ack(false); err != nil {
		return fmt.Errorf("failed to ack after republish: %w", err)
	}

	return nil
}

func (c *RabbitMQConsumer) Close() error {
	if c == nil {
		return nil
	}
	if c.channel != nil {
		_ = c.channel.Cancel(c.consumerTag, false)
		if err := c.channel.Close(); err != nil {
			return err
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}

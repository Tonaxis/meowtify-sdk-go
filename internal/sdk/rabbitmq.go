package meowtify

import (
	"context"
	"errors"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitConsumerConfig configures a durable RabbitMQ topic consumer for
// Meowtify delivery jobs.
type RabbitConsumerConfig struct {
	// URL is the RabbitMQ connection URL.
	URL string

	// ExchangeName is the durable topic exchange that receives delivery jobs.
	ExchangeName string

	// QueueName is the durable queue consumed by this worker.
	QueueName string

	// RoutingKey binds QueueName to ExchangeName, for example consumer.discord.
	RoutingKey string

	// Prefetch limits the number of unacknowledged messages delivered at once.
	Prefetch int

	// RequeueOnError controls whether failed messages are requeued.
	RequeueOnError bool
}

// RabbitDeliveryMessage is passed to RabbitDeliveryHandler for every parsed
// Meowtify delivery job.
type RabbitDeliveryMessage struct {
	Job DeliveryJob
	Raw amqp.Delivery
}

// RabbitDeliveryHandler handles one parsed Meowtify delivery message.
//
// Returning nil acknowledges the RabbitMQ message. Returning an error
// negatively acknowledges it using RabbitConsumerConfig.RequeueOnError.
type RabbitDeliveryHandler func(context.Context, RabbitDeliveryMessage) error

// RabbitDeliveryConsumer owns connection, queue declaration, binding,
// consumption, parsing, acknowledgements, and shutdown for delivery workers.
type RabbitDeliveryConsumer struct {
	config RabbitConsumerConfig
	conn   *amqp.Connection
	ch     *amqp.Channel
}

// NewRabbitDeliveryConsumer creates a RabbitMQ delivery consumer.
func NewRabbitDeliveryConsumer(config RabbitConsumerConfig) *RabbitDeliveryConsumer {
	return &RabbitDeliveryConsumer{config: config}
}

// Start connects to RabbitMQ and consumes parsed Meowtify delivery jobs until
// ctx is cancelled or a setup error occurs.
func (c *RabbitDeliveryConsumer) Start(ctx context.Context, handler RabbitDeliveryHandler) error {
	if handler == nil {
		return errors.New("handler is required")
	}

	conn, err := amqp.Dial(c.config.URL)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	c.conn = conn
	c.ch = ch

	if err := ch.ExchangeDeclare(c.config.ExchangeName, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(c.config.QueueName, true, false, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(c.config.QueueName, c.config.RoutingKey, c.config.ExchangeName, false, nil); err != nil {
		return err
	}

	prefetch := c.config.Prefetch
	if prefetch <= 0 {
		prefetch = 10
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		return err
	}

	deliveries, err := ch.Consume(c.config.QueueName, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case raw, ok := <-deliveries:
			if !ok {
				return nil
			}

			job, err := ParseDeliveryJob(raw.Body)
			if err == nil {
				err = handler(ctx, RabbitDeliveryMessage{Job: job, Raw: raw})
			}

			if err != nil {
				log.Printf("meowtify delivery message failed: %v", err)
				_ = raw.Nack(false, c.config.RequeueOnError)
				continue
			}

			_ = raw.Ack(false)
		}
	}
}

// Stop closes the RabbitMQ channel and connection.
func (c *RabbitDeliveryConsumer) Stop() error {
	var result error
	if c.ch != nil {
		if err := c.ch.Close(); err != nil {
			result = errors.Join(result, err)
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			result = errors.Join(result, err)
		}
	}

	return result
}

package rabbitmq

import (
	"context"
	"fmt"
	"sync"

	"github.com/md-shadhin-mia/gomed-shared/messaging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	wg      sync.WaitGroup
	closing chan struct{}
}

func NewConsumer(url string) (*Consumer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	return &Consumer{
		conn:    conn,
		channel: ch,
		closing: make(chan struct{}),
	}, nil
}

func (c *Consumer) Subscribe(topic string, handler messaging.ConsumeHandler) error {
	// In RabbitMQ, we consume from a queue. We'll treat 'topic' as the queue name.
	// Ensure the queue exists
	_, err := c.channel.QueueDeclare(
		topic, // name
		true,  // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	msgs, err := c.channel.Consume(
		topic, // queue
		"",    // consumer
		false, // auto-ack (we will ack manually if needed or auto? Let's do auto for specific handler but better manual... let's stick to auto-ack false and ack in wrapper)
		// Wait, the interface doesn't support Ack/Nack explicitly in handler return?
		// Handler returns error. If error -> Nack? If nil -> Ack?
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for {
			select {
			case d, ok := <-msgs:
				if !ok {
					return
				}
				
				headers := make(map[string]string)
				for k, v := range d.Headers {
					if s, ok := v.(string); ok {
						headers[k] = s
					}
				}

				msg := messaging.Message{
					Topic:   topic, // or d.RoutingKey
					Value:   d.Body,
					Headers: headers,
					// Key? RabbitMQ doesn't really have a Key like Kafka
				}

				// Create a context
				ctx := context.Background() 
				
				err := handler(ctx, msg)
				if err != nil {
					// Nack (requeue or not? Let's say requeue for now or dead letter)
					d.Nack(false, true)
				} else {
					d.Ack(false)
				}
				
			case <-c.closing:
				return
			}
		}
	}()

	return nil
}

func (c *Consumer) Close() error {
	close(c.closing)
	// Wait for consumers? 
	// The waitgroup is good but channel.Close() might kill the delivery chan
	
	if err := c.channel.Close(); err != nil {
		return err
	}
	return c.conn.Close()
}

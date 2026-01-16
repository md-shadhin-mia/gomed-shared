package rabbitmq

import (
	"context"
	"fmt"
	"time"

	"github.com/md-shadhin-mia/gomed-shared/messaging"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewProducer(url string) (*Producer, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	return &Producer{
		conn:    conn,
		channel: ch,
	}, nil
}

func (p *Producer) Publish(ctx context.Context, msg messaging.Message) error {
	// For RabbitMQ, we use the Topic as the routing key or queue name directly for simplicity.
	// You might want to make exchange configurable.
	// We will assume default exchange and Topic as Routing Key.
	
	publishing := amqp.Publishing{
		ContentType: "text/plain",
		Body:        msg.Value,
		Headers:     tableFromMap(msg.Headers),
		Timestamp:   time.Now(),
	}

	// We publish to the default exchange with the routing key being the topic.
	// This sends the message to the queue named by 'Topic'.
	// Or we could take exchange as an argument?
	// The interface has Topic. Let's treat Topic as RoutingKey, and Exchange as empty (default).
	// If exchange support is needed, we might need a richer Message struct or configuration.
	
	return p.channel.PublishWithContext(ctx,
		"",        // exchange
		msg.Topic, // routing key
		false,     // mandatory
		false,     // immediate
		publishing,
	)
}

func (p *Producer) Close() error {
	if err := p.channel.Close(); err != nil {
		return err
	}
	return p.conn.Close()
}

func tableFromMap(m map[string]string) amqp.Table {
	t := make(amqp.Table)
	for k, v := range m {
		t[k] = v
	}
	return t
}

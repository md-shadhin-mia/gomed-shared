package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/md-shadhin-mia/gomed-shared/messaging"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	groupID string
	readers []*kafka.Reader
	wg      sync.WaitGroup
	mu      sync.Mutex
	closing chan struct{}
}

func NewConsumer(brokers []string, groupID string) *Consumer {
	return &Consumer{
		brokers: brokers,
		groupID: groupID,
		readers: make([]*kafka.Reader, 0),
		closing: make(chan struct{}),
	}
}

func (c *Consumer) Subscribe(topic string, handler messaging.ConsumeHandler) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  c.groupID,
		Topic:    topic,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	c.readers = append(c.readers, r)
	c.wg.Add(1)

	go func(reader *kafka.Reader) {
		defer c.wg.Done()
		defer reader.Close()

		for {
			// Check if we are closing
			select {
			case <-c.closing:
				return
			default:
			}

			// Read with a context that we can cancel or timeout if needed,
			// but Reader.FetchMessage/ReadMessage is blocking.
			// Using a small timeout context loop allows checking c.closing more often?
			// Or just rely on reader.Close() unblocking ReadMessage.
			// kafka-go ReadMessage blocks until a message is received.
			// If we close the reader, it returns io.EOF or similar error.

			m, err := reader.ReadMessage(context.Background())
			if err != nil {
				// If closing, this error is expected
				select {
				case <-c.closing:
					return
				default:
					fmt.Printf("error reading message: %v\n", err)
					// Backoff?
					time.Sleep(time.Second)
					continue
				}
			}
			
			headers := make(map[string]string)
			for _, h := range m.Headers {
				headers[string(h.Key)] = string(h.Value)
			}

			msg := messaging.Message{
				Topic:     m.Topic,
				Key:       m.Key,
				Value:     m.Value,
				Headers:   headers,
				Partition: m.Partition,
				Offset:    m.Offset,
			}
			
			// Handle the message
			// We can pass a new context or the background one
			if err := handler(context.Background(), msg); err != nil {
				// Error handling: Commit? Retry?
				// Kafka auto-commit is enabled by default in ReaderConfig (CommitInterval).
				// If we want manual commit (explicit ack), we should config Reader with CommitInterval: 0
				// and use reader.CommitMessages.
				// For the interface simplicity, we assume auto-commit or handled by library for now,
				// unless we want to change interface to support explicit Ack.
				// The ConsumeHandler returns error.
				fmt.Printf("handler error: %v\n", err)
			}
		}
	}(r)

	return nil
}

func (c *Consumer) Close() error {
	close(c.closing)
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// Close all readers to unblock ReadMessage
	var err error
	for _, r := range c.readers {
		if e := r.Close(); e != nil {
			err = e
		}
	}
	
	c.wg.Wait()
	return err
}

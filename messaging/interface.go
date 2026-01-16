package messaging

import "context"

type Message struct {
	Topic     string
	Key       []byte
	Value     []byte
	Headers   map[string]string
	Partition int
	Offset    int64
}

type Producer interface {
	Publish(ctx context.Context, msg Message) error
	Close() error
}

type ConsumeHandler func(ctx context.Context, msg Message) error

type Consumer interface {
	Subscribe(topic string, handler ConsumeHandler) error
	Close() error
}

// Package kafka provides thin Kafka producer + consumer wrappers built on
// segmentio/kafka-go. The wrappers exist to keep the rest of the codebase
// independent of the underlying client library — swapping to franz-go later
// would only touch this package.
package kafka

import (
	"context"
	"fmt"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

// Producer publishes messages to one or more topics. Safe for concurrent use.
type Producer struct {
	writer *kafkago.Writer
}

func NewProducer(brokers []string) *Producer {
	return &Producer{
		writer: &kafkago.Writer{
			Addr:                   kafkago.TCP(brokers...),
			Balancer:               &kafkago.LeastBytes{},
			RequiredAcks:           kafkago.RequireAll, // strongest durability
			BatchTimeout:           100 * time.Millisecond,
			WriteTimeout:           5 * time.Second,
			AllowAutoTopicCreation: false, // topics are managed via Terraform / kafka-init
		},
	}
}

// Publish writes a single message to the named topic. Blocks until the
// broker acks (or the ctx is cancelled).
func (p *Producer) Publish(ctx context.Context, topic string, key, value []byte) error {
	if err := p.writer.WriteMessages(ctx, kafkago.Message{
		Topic: topic,
		Key:   key,
		Value: value,
		Time:  time.Now(),
	}); err != nil {
		return fmt.Errorf("publish to %s: %w", topic, err)
	}
	return nil
}

func (p *Producer) Close() error {
	if p.writer == nil {
		return nil
	}
	return p.writer.Close()
}

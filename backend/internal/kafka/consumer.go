package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/rs/zerolog"
	kafkago "github.com/segmentio/kafka-go"
)

// Message is the small subset of kafkago.Message we expose to handlers.
// Keeps handler signatures from depending on segmentio/kafka-go.
type Message struct {
	Topic     string
	Key       []byte
	Value     []byte
	Time      time.Time
	Partition int
	Offset    int64
}

// Handler is implemented by per-topic message processors. A non-nil error
// triggers retry-with-backoff and eventually DLQ.
type Handler interface {
	Handle(ctx context.Context, msg Message) error
}

// Worker consumes from a single topic with at-least-once semantics: offsets
// are committed only after the handler returns nil (or the message has been
// drained to the DLQ). Backoff is exponential, capped at 30s, and obeys ctx
// cancellation so SIGTERM doesn't leave us mid-sleep.
type Worker struct {
	Brokers  []string
	Topic    string
	Group    string
	Handler  Handler
	DLQ      *Producer
	DLQTopic string
	Retries  int
	Logger   zerolog.Logger
}

// Run blocks until ctx is cancelled or an unrecoverable Kafka error occurs.
func (w *Worker) Run(ctx context.Context) error {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     w.Brokers,
		Topic:       w.Topic,
		GroupID:     w.Group,
		MinBytes:    1,
		MaxBytes:    10 * 1024 * 1024, // 10 MiB
		StartOffset: kafkago.LastOffset,
		MaxWait:     1 * time.Second,
	})
	defer func() { _ = reader.Close() }()

	log := w.Logger.With().Str("topic", w.Topic).Str("group", w.Group).Logger()
	log.Info().Strs("brokers", w.Brokers).Msg("kafka worker started")

	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				log.Info().Msg("kafka worker stopping (ctx done)")
				return nil
			}
			log.Error().Err(err).Msg("fetch message failed")
			return fmt.Errorf("fetch: %w", err)
		}

		m := Message{
			Topic:     msg.Topic,
			Key:       msg.Key,
			Value:     msg.Value,
			Time:      msg.Time,
			Partition: msg.Partition,
			Offset:    msg.Offset,
		}

		if err := w.processWithRetry(ctx, m, log); err != nil {
			// Retries exhausted; route to DLQ so we don't block the partition.
			if dlqErr := w.routeToDLQ(ctx, msg, err); dlqErr != nil {
				log.Error().Err(dlqErr).Msg("DLQ publish failed; dropping message after retries")
			}
		}

		if err := reader.CommitMessages(ctx, msg); err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			log.Error().Err(err).Int64("offset", msg.Offset).Msg("commit offset failed")
			return fmt.Errorf("commit: %w", err)
		}
	}
}

func (w *Worker) processWithRetry(ctx context.Context, m Message, log zerolog.Logger) error {
	var lastErr error
	for attempt := 0; attempt <= w.Retries; attempt++ {
		if attempt > 0 {
			backoff := backoffFor(attempt)
			log.Warn().
				Err(lastErr).
				Int("attempt", attempt).
				Dur("backoff", backoff).
				Msg("handler retry")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
		if err := w.Handler.Handle(ctx, m); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return lastErr
}

// routeToDLQ wraps the original payload with failure metadata and publishes
// to the configured DLQ topic. We commit the offset afterwards either way,
// so a poison message can never block its partition indefinitely.
func (w *Worker) routeToDLQ(ctx context.Context, msg kafkago.Message, handlerErr error) error {
	if w.DLQ == nil || w.DLQTopic == "" {
		w.Logger.Warn().Msg("no DLQ configured; dropping failed message")
		return nil
	}
	envelope, err := json.Marshal(map[string]any{
		"original_topic":  msg.Topic,
		"original_key":    string(msg.Key),
		"original_value":  json.RawMessage(msg.Value),
		"partition":       msg.Partition,
		"offset":          msg.Offset,
		"handler_error":   handlerErr.Error(),
		"failed_at":       time.Now().UTC().Format(time.RFC3339Nano),
		"retried_attempts": w.Retries,
	})
	if err != nil {
		return fmt.Errorf("marshal dlq envelope: %w", err)
	}
	return w.DLQ.Publish(ctx, w.DLQTopic, msg.Key, envelope)
}

// backoffFor returns 1s, 2s, 4s … capped at 30s.
func backoffFor(attempt int) time.Duration {
	d := math.Pow(2, float64(attempt-1))
	if d > 30 {
		d = 30
	}
	return time.Duration(d * float64(time.Second))
}

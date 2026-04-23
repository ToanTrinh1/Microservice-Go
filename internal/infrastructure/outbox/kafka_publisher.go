package outbox

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// KafkaOutboxPublisher publishes outbox entries to Kafka
type KafkaOutboxPublisher struct {
	writer *kafka.Writer
	logger *zap.Logger
}

// NewKafkaOutboxPublisher creates a new Kafka outbox publisher
func NewKafkaOutboxPublisher(writer *kafka.Writer, logger *zap.Logger) *KafkaOutboxPublisher {
	return &KafkaOutboxPublisher{
		writer: writer,
		logger: logger,
	}
}

// Publish publishes an outbox entry to Kafka
func (p *KafkaOutboxPublisher) Publish(ctx context.Context, entry *OutboxEntry) error {
	msg := kafka.Message{
		Key:   []byte(entry.AggregateID),
		Value: entry.Payload,
		Headers: []kafka.Header{
			{Key: "event_id", Value: []byte(entry.ID)},
			{Key: "event_type", Value: []byte(entry.EventType)},
			{Key: "aggregate_type", Value: []byte(entry.AggregateType)},
			{Key: "aggregate_id", Value: []byte(entry.AggregateID)},
		},
		Time: time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error("Failed to publish to Kafka",
			zap.String("event_id", entry.ID),
			zap.String("event_type", entry.EventType),
			zap.Error(err),
		)
		return err
	}

	p.logger.Debug("Published to Kafka",
		zap.String("event_id", entry.ID),
		zap.String("event_type", entry.EventType),
	)
	return nil
}

// Ensure KafkaOutboxPublisher implements OutboxPublisher
var _ OutboxPublisher = (*KafkaOutboxPublisher)(nil)

// OutboxMessage represents the message structure published to Kafka
type OutboxMessage struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Payload       json.RawMessage `json:"payload"`
	OccurredAt    string          `json:"occurred_at"`
}

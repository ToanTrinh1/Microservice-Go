package messaging

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/segmentio/kafka-go"
)

// KafkaEventBus implements shared.EventBus using Kafka
type KafkaEventBus struct {
	writer   *kafka.Writer
	handlers map[string][]shared.EventHandler
	mu       sync.RWMutex
}

// NewKafkaEventBus creates a new Kafka event bus
func NewKafkaEventBus(writer *kafka.Writer) *KafkaEventBus {
	return &KafkaEventBus{
		writer:   writer,
		handlers: make(map[string][]shared.EventHandler),
	}
}

// Publish publishes a single event
func (b *KafkaEventBus) Publish(ctx context.Context, event shared.DomainEvent) error {
	if b.writer == nil {
		// If no writer, just call local handlers
		return b.callLocalHandlers(event)
	}

	// Serialize event
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	// Publish to Kafka
	msg := kafka.Message{
		Key:   []byte(event.EventType()),
		Value: data,
		Time:  time.Now(),
	}

	if err := b.writer.WriteMessages(ctx, msg); err != nil {
		return err
	}

	// Also call local handlers
	return b.callLocalHandlers(event)
}

// PublishAll publishes multiple events
func (b *KafkaEventBus) PublishAll(ctx context.Context, events []shared.DomainEvent) error {
	for _, event := range events {
		if err := b.Publish(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe subscribes a handler to an event type
func (b *KafkaEventBus) Subscribe(eventType string, handler shared.EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Unsubscribe removes a handler from an event type
func (b *KafkaEventBus) Unsubscribe(eventType string, handler shared.EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers := b.handlers[eventType]
	for i, h := range handlers {
		if h == handler {
			b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			return
		}
	}
}

func (b *KafkaEventBus) callLocalHandlers(event shared.DomainEvent) error {
	b.mu.RLock()
	handlers := b.handlers[event.EventType()]
	b.mu.RUnlock()

	for _, handler := range handlers {
		if handler.CanHandle(event.EventType()) {
			if err := handler.Handle(event); err != nil {
				// Log error but continue
			}
		}
	}
	return nil
}

// Ensure KafkaEventBus implements shared.EventBus
var _ shared.EventBus = (*KafkaEventBus)(nil)

// InMemoryEventBus is an in-memory event bus for testing
type InMemoryEventBus struct {
	handlers map[string][]shared.EventHandler
	events   []shared.DomainEvent
	mu       sync.RWMutex
}

// NewInMemoryEventBus creates a new in-memory event bus
func NewInMemoryEventBus() *InMemoryEventBus {
	return &InMemoryEventBus{
		handlers: make(map[string][]shared.EventHandler),
		events:   make([]shared.DomainEvent, 0),
	}
}

// Publish publishes a single event
func (b *InMemoryEventBus) Publish(ctx context.Context, event shared.DomainEvent) error {
	b.mu.Lock()
	b.events = append(b.events, event)
	handlers := b.handlers[event.EventType()]
	b.mu.Unlock()

	for _, handler := range handlers {
		if handler.CanHandle(event.EventType()) {
			if err := handler.Handle(event); err != nil {
				return err
			}
		}
	}
	return nil
}

// PublishAll publishes multiple events
func (b *InMemoryEventBus) PublishAll(ctx context.Context, events []shared.DomainEvent) error {
	for _, event := range events {
		if err := b.Publish(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe subscribes a handler to an event type
func (b *InMemoryEventBus) Subscribe(eventType string, handler shared.EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Unsubscribe removes a handler from an event type
func (b *InMemoryEventBus) Unsubscribe(eventType string, handler shared.EventHandler) {
	b.mu.Lock()
	defer b.mu.Unlock()

	handlers := b.handlers[eventType]
	for i, h := range handlers {
		if h == handler {
			b.handlers[eventType] = append(handlers[:i], handlers[i+1:]...)
			return
		}
	}
}

// GetEvents returns all published events (for testing)
func (b *InMemoryEventBus) GetEvents() []shared.DomainEvent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.events
}

// Clear clears all events (for testing)
func (b *InMemoryEventBus) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.events = make([]shared.DomainEvent, 0)
}

// Ensure InMemoryEventBus implements shared.EventBus
var _ shared.EventBus = (*InMemoryEventBus)(nil)

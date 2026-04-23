package shared

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

// DomainEvent represents a base domain event
type DomainEvent interface {
	EventID() string
	EventType() string
	AggregateID() string
	AggregateType() string
	OccurredAt() time.Time
	Payload() interface{}
}

// BaseEvent provides common event fields
type BaseEvent struct {
	ID            string      `json:"id"`
	Type          string      `json:"type"`
	AggregateID_  string      `json:"aggregateId"`
	AggregateType_ string     `json:"aggregateType"`
	OccurredAt_   time.Time   `json:"occurredAt"`
	Data          interface{} `json:"data"`
}

func (e BaseEvent) EventID() string        { return e.ID }
func (e BaseEvent) EventType() string      { return e.Type }
func (e BaseEvent) AggregateID() string    { return e.AggregateID_ }
func (e BaseEvent) AggregateType() string  { return e.AggregateType_ }
func (e BaseEvent) OccurredAt() time.Time  { return e.OccurredAt_ }
func (e BaseEvent) Payload() interface{}   { return e.Data }

// newEventID generates a UUID v4 using crypto/rand (no external dependency)
func newEventID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// NewBaseEvent creates a new base event
func NewBaseEvent(eventType, aggregateID, aggregateType string, data interface{}) BaseEvent {
	return BaseEvent{
		ID:             newEventID(),
		Type:           eventType,
		AggregateID_:   aggregateID,
		AggregateType_: aggregateType,
		OccurredAt_:    time.Now().UTC(),
		Data:           data,
	}
}

// EventPublisher defines the interface for publishing domain events
type EventPublisher interface {
	Publish(ctx context.Context, event DomainEvent) error
	PublishAll(ctx context.Context, events []DomainEvent) error
}

// EventHandler handles domain events
type EventHandler interface {
	Handle(event DomainEvent) error
	CanHandle(eventType string) bool
}

// EventBus manages event publishing and subscription
type EventBus interface {
	EventPublisher
	Subscribe(eventType string, handler EventHandler)
	Unsubscribe(eventType string, handler EventHandler)
}

// AggregateRoot is the base for all aggregate roots
type AggregateRoot struct {
	version int64
	events  []DomainEvent
}

// Version returns the current version of the aggregate
func (a *AggregateRoot) Version() int64 {
	return a.version
}

// SetVersion sets the version (used by Reconstitute to restore from DB)
func (a *AggregateRoot) SetVersion(v int64) {
	a.version = v
}

// IncrementVersion increments the version (called before persistence)
func (a *AggregateRoot) IncrementVersion() {
	a.version++
}

// AddEvent adds a domain event to the aggregate
func (a *AggregateRoot) AddEvent(event DomainEvent) {
	a.events = append(a.events, event)
}

// DomainEvents returns all uncommitted domain events
func (a *AggregateRoot) DomainEvents() []DomainEvent {
	return a.events
}

// ClearEvents clears all uncommitted events
func (a *AggregateRoot) ClearEvents() {
	a.events = nil
}

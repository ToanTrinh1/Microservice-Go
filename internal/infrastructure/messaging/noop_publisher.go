package messaging

import (
	"context"

	"github.com/gunk2/go-base/internal/domain/shared"
)

// NoOpEventPublisher is a no-operation event publisher for when events are not needed
type NoOpEventPublisher struct{}

// NewNoOpEventPublisher creates a new no-op event publisher
func NewNoOpEventPublisher() *NoOpEventPublisher {
	return &NoOpEventPublisher{}
}

// Publish does nothing
func (p *NoOpEventPublisher) Publish(_ context.Context, _ shared.DomainEvent) error {
	return nil
}

// PublishAll does nothing
func (p *NoOpEventPublisher) PublishAll(_ context.Context, _ []shared.DomainEvent) error {
	return nil
}

// Ensure NoOpEventPublisher implements shared.EventPublisher
var _ shared.EventPublisher = (*NoOpEventPublisher)(nil)

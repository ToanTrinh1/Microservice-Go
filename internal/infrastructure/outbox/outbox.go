package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/gunk2/go-base/internal/domain/shared"
	"github.com/google/uuid"
)

// OutboxStatus represents the status of an outbox entry
type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "pending"
	OutboxStatusPublished OutboxStatus = "published"
	OutboxStatusFailed    OutboxStatus = "failed"
)

// OutboxEntry represents an entry in the outbox table
type OutboxEntry struct {
	ID            string       `json:"id"`
	AggregateType string       `json:"aggregate_type"`
	AggregateID   string       `json:"aggregate_id"`
	EventType     string       `json:"event_type"`
	Payload       []byte       `json:"payload"`
	Status        OutboxStatus `json:"status"`
	RetryCount    int          `json:"retry_count"`
	CreatedAt     time.Time    `json:"created_at"`
	PublishedAt   *time.Time   `json:"published_at,omitempty"`
	Error         string       `json:"error,omitempty"`
}

// OutboxRepository defines the interface for outbox persistence
type OutboxRepository interface {
	// Save saves an outbox entry (within a transaction)
	Save(ctx context.Context, tx *sql.Tx, entry *OutboxEntry) error

	// SaveWithDB saves an outbox entry using the DB connection
	SaveWithDB(ctx context.Context, entry *OutboxEntry) error

	// GetPending retrieves pending entries for processing
	GetPending(ctx context.Context, limit int) ([]*OutboxEntry, error)

	// MarkPublished marks an entry as published
	MarkPublished(ctx context.Context, id string) error

	// MarkFailed marks an entry as failed with an error message
	MarkFailed(ctx context.Context, id string, err string) error

	// IncrementRetry increments the retry count
	IncrementRetry(ctx context.Context, id string) error

	// DeleteOld deletes old published entries
	DeleteOld(ctx context.Context, olderThan time.Duration) error
}

// OutboxPublisher publishes events from the outbox to a message broker
type OutboxPublisher interface {
	// Publish publishes an outbox entry to the message broker
	Publish(ctx context.Context, entry *OutboxEntry) error
}

// OutboxProcessor processes pending outbox entries
type OutboxProcessor struct {
	repo        OutboxRepository
	publisher   OutboxPublisher
	batchSize   int
	maxRetries  int
	pollInterval time.Duration
}

// NewOutboxProcessor creates a new outbox processor
func NewOutboxProcessor(repo OutboxRepository, publisher OutboxPublisher) *OutboxProcessor {
	return &OutboxProcessor{
		repo:         repo,
		publisher:    publisher,
		batchSize:    100,
		maxRetries:   3,
		pollInterval: 5 * time.Second,
	}
}

// Start starts the outbox processor
func (p *OutboxProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.processBatch(ctx)
		}
	}
}

// processBatch processes a batch of pending entries
func (p *OutboxProcessor) processBatch(ctx context.Context) {
	entries, err := p.repo.GetPending(ctx, p.batchSize)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.RetryCount >= p.maxRetries {
			_ = p.repo.MarkFailed(ctx, entry.ID, "max retries exceeded")
			continue
		}

		if err := p.publisher.Publish(ctx, entry); err != nil {
			_ = p.repo.IncrementRetry(ctx, entry.ID)
			continue
		}

		_ = p.repo.MarkPublished(ctx, entry.ID)
	}
}

// CreateOutboxEntry creates an outbox entry from a domain event
func CreateOutboxEntry(event shared.DomainEvent) (*OutboxEntry, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}

	return &OutboxEntry{
		ID:            uuid.New().String(),
		AggregateType: event.AggregateType(),
		AggregateID:   event.AggregateID(),
		EventType:     event.EventType(),
		Payload:       payload,
		Status:        OutboxStatusPending,
		RetryCount:    0,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

// TransactionalOutbox implements shared.EventPublisher by saving events to the outbox table.
// When called within a UoW transaction (tx in context), events are saved in the same transaction.
type TransactionalOutbox struct {
	outboxRepo OutboxRepository
}

// NewTransactionalOutbox creates a new transactional outbox
func NewTransactionalOutbox(outboxRepo OutboxRepository) *TransactionalOutbox {
	return &TransactionalOutbox{
		outboxRepo: outboxRepo,
	}
}

// Publish saves a single domain event to the outbox
func (t *TransactionalOutbox) Publish(ctx context.Context, event shared.DomainEvent) error {
	entry, err := CreateOutboxEntry(event)
	if err != nil {
		return err
	}
	return t.outboxRepo.SaveWithDB(ctx, entry)
}

// PublishAll saves multiple domain events to the outbox
func (t *TransactionalOutbox) PublishAll(ctx context.Context, events []shared.DomainEvent) error {
	for _, event := range events {
		if err := t.Publish(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

// Ensure TransactionalOutbox implements shared.EventPublisher
var _ shared.EventPublisher = (*TransactionalOutbox)(nil)

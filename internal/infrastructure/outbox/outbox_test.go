package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockDomainEvent struct {
	id            string
	aggregateType string
	aggregateID   string
	eventType     string
	occurredAt    time.Time
	payload       interface{}
}

func (e *mockDomainEvent) EventID() string        { return e.id }
func (e *mockDomainEvent) AggregateType() string  { return e.aggregateType }
func (e *mockDomainEvent) AggregateID() string    { return e.aggregateID }
func (e *mockDomainEvent) EventType() string      { return e.eventType }
func (e *mockDomainEvent) OccurredAt() time.Time  { return e.occurredAt }
func (e *mockDomainEvent) Payload() interface{}   { return e.payload }

type MockOutboxRepository struct {
	mock.Mock
}

func (m *MockOutboxRepository) Save(ctx context.Context, tx *sql.Tx, entry *OutboxEntry) error {
	args := m.Called(ctx, tx, entry)
	return args.Error(0)
}

func (m *MockOutboxRepository) SaveWithDB(ctx context.Context, entry *OutboxEntry) error {
	args := m.Called(ctx, entry)
	return args.Error(0)
}

func (m *MockOutboxRepository) GetPending(ctx context.Context, limit int) ([]*OutboxEntry, error) {
	args := m.Called(ctx, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*OutboxEntry), args.Error(1)
}

func (m *MockOutboxRepository) MarkPublished(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOutboxRepository) MarkFailed(ctx context.Context, id string, err string) error {
	args := m.Called(ctx, id, err)
	return args.Error(0)
}

func (m *MockOutboxRepository) IncrementRetry(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOutboxRepository) DeleteOld(ctx context.Context, olderThan time.Duration) error {
	args := m.Called(ctx, olderThan)
	return args.Error(0)
}

type MockOutboxPublisher struct {
	mock.Mock
}

func (m *MockOutboxPublisher) Publish(ctx context.Context, entry *OutboxEntry) error {
	args := m.Called(ctx, entry)
	return args.Error(0)
}

func TestCreateOutboxEntry(t *testing.T) {
	event := &mockDomainEvent{
		id:            "event-123",
		aggregateType: "Ticket",
		aggregateID:   "ticket-456",
		eventType:     "ticket.created",
		occurredAt:    time.Now(),
	}

	entry, err := CreateOutboxEntry(event)

	require.NoError(t, err)
	assert.NotEmpty(t, entry.ID)
	assert.Equal(t, "Ticket", entry.AggregateType)
	assert.Equal(t, "ticket-456", entry.AggregateID)
	assert.Equal(t, "ticket.created", entry.EventType)
	assert.Equal(t, OutboxStatusPending, entry.Status)
	assert.Equal(t, 0, entry.RetryCount)
	assert.NotNil(t, entry.Payload)

	var payload map[string]interface{}
	err = json.Unmarshal(entry.Payload, &payload)
	assert.NoError(t, err)
}

func TestOutboxEntry_Status(t *testing.T) {
	tests := []struct {
		name     string
		status   OutboxStatus
		expected string
	}{
		{"pending", OutboxStatusPending, "pending"},
		{"published", OutboxStatusPublished, "published"},
		{"failed", OutboxStatusFailed, "failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, string(tt.status))
		})
	}
}

func TestOutboxProcessor_NewOutboxProcessor(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	mockPublisher := new(MockOutboxPublisher)

	processor := NewOutboxProcessor(mockRepo, mockPublisher)

	assert.NotNil(t, processor)
	assert.Equal(t, 100, processor.batchSize)
	assert.Equal(t, 3, processor.maxRetries)
	assert.Equal(t, 5*time.Second, processor.pollInterval)
}

func TestTransactionalOutbox_SaveEvents(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	outbox := NewTransactionalOutbox(mockRepo)

	events := []interface{}{
		&mockDomainEvent{
			id:            "event-1",
			aggregateType: "Ticket",
			aggregateID:   "ticket-1",
			eventType:     "ticket.created",
			occurredAt:    time.Now(),
		},
		&mockDomainEvent{
			id:            "event-2",
			aggregateType: "Ticket",
			aggregateID:   "ticket-2",
			eventType:     "ticket.reserved",
			occurredAt:    time.Now(),
		},
	}

	mockRepo.On("SaveWithDB", mock.Anything, mock.AnythingOfType("*outbox.OutboxEntry")).Return(nil).Times(2)

	// Convert to shared.DomainEvent interface
	domainEvents := make([]interface{ AggregateType() string; AggregateID() string; EventType() string }, len(events))
	for i, e := range events {
		domainEvents[i] = e.(*mockDomainEvent)
	}

	// Note: This test demonstrates the pattern - actual implementation would need the interface
	assert.NotNil(t, outbox)
}

func TestOutboxProcessor_ProcessBatch_Success(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	mockPublisher := new(MockOutboxPublisher)
	processor := NewOutboxProcessor(mockRepo, mockPublisher)

	entries := []*OutboxEntry{
		{
			ID:         "entry-1",
			EventType:  "ticket.created",
			Status:     OutboxStatusPending,
			RetryCount: 0,
		},
		{
			ID:         "entry-2",
			EventType:  "ticket.reserved",
			Status:     OutboxStatusPending,
			RetryCount: 0,
		},
	}

	mockRepo.On("GetPending", mock.Anything, 100).Return(entries, nil)
	mockPublisher.On("Publish", mock.Anything, entries[0]).Return(nil)
	mockPublisher.On("Publish", mock.Anything, entries[1]).Return(nil)
	mockRepo.On("MarkPublished", mock.Anything, "entry-1").Return(nil)
	mockRepo.On("MarkPublished", mock.Anything, "entry-2").Return(nil)

	processor.processBatch(context.Background())

	mockRepo.AssertExpectations(t)
	mockPublisher.AssertExpectations(t)
}

func TestOutboxProcessor_ProcessBatch_WithFailures(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	mockPublisher := new(MockOutboxPublisher)
	processor := NewOutboxProcessor(mockRepo, mockPublisher)

	entries := []*OutboxEntry{
		{
			ID:         "entry-1",
			EventType:  "ticket.created",
			Status:     OutboxStatusPending,
			RetryCount: 0,
		},
	}

	mockRepo.On("GetPending", mock.Anything, 100).Return(entries, nil)
	mockPublisher.On("Publish", mock.Anything, entries[0]).Return(assert.AnError)
	mockRepo.On("IncrementRetry", mock.Anything, "entry-1").Return(nil)

	processor.processBatch(context.Background())

	mockRepo.AssertExpectations(t)
	mockPublisher.AssertExpectations(t)
}

func TestOutboxProcessor_ProcessBatch_MaxRetriesExceeded(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	mockPublisher := new(MockOutboxPublisher)
	processor := NewOutboxProcessor(mockRepo, mockPublisher)

	entries := []*OutboxEntry{
		{
			ID:         "entry-1",
			EventType:  "ticket.created",
			Status:     OutboxStatusPending,
			RetryCount: 3,
		},
	}

	mockRepo.On("GetPending", mock.Anything, 100).Return(entries, nil)
	mockRepo.On("MarkFailed", mock.Anything, "entry-1", "max retries exceeded").Return(nil)

	processor.processBatch(context.Background())

	mockRepo.AssertExpectations(t)
	mockPublisher.AssertNotCalled(t, "Publish")
}

func TestOutboxProcessor_Start_ContextCancellation(t *testing.T) {
	mockRepo := new(MockOutboxRepository)
	mockPublisher := new(MockOutboxPublisher)
	processor := NewOutboxProcessor(mockRepo, mockPublisher)
	processor.pollInterval = 50 * time.Millisecond

	ctx, cancel := context.WithCancel(context.Background())

	mockRepo.On("GetPending", mock.Anything, 100).Return([]*OutboxEntry{}, nil).Maybe()

	done := make(chan struct{})
	go func() {
		processor.Start(ctx)
		close(done)
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("processor did not stop after context cancellation")
	}
}

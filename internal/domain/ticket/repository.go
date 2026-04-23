package ticket

import "context"

// WriteRepository defines write operations (for CQRS command side)
type WriteRepository interface {
	// Save persists a ticket item (create or update)
	Save(ctx context.Context, item *TicketItem) error

	// UpdateStock updates only the stock information
	UpdateStock(ctx context.Context, id TicketID, stock Stock) error
}

// ReadRepository defines read-only operations (for CQRS query side)
type ReadRepository interface {
	// FindByID retrieves a ticket item by ID
	FindByID(ctx context.Context, id TicketID) (*TicketItem, error)
}

// Repository combines read and write operations
type Repository interface {
	WriteRepository
	ReadRepository
}

// CacheRepository defines the interface for ticket caching
type CacheRepository interface {
	// Get retrieves a ticket item from cache
	Get(ctx context.Context, id TicketID) (*TicketItem, error)

	// Set stores a ticket item in cache
	Set(ctx context.Context, item *TicketItem) error

	// Delete removes a ticket item from cache
	Delete(ctx context.Context, id TicketID) error

	// GetWithLock retrieves with distributed lock (prevents cache stampede)
	// Uses SWR (Stale-While-Revalidate) pattern for optimal performance
	GetWithLock(ctx context.Context, id TicketID, loader func() (*TicketItem, error)) (*TicketItem, error)

	// GetPreEncodedJSON returns pre-encoded JSON from cache (for API responses)
	GetPreEncodedJSON(ctx context.Context, id TicketID) ([]byte, error)

	// PublishInvalidation publishes cache invalidation event via Pub/Sub
	PublishInvalidation(ctx context.Context, id TicketID) error

	// StartInvalidationSubscriber starts listening for invalidation events
	StartInvalidationSubscriber(ctx context.Context) error
}

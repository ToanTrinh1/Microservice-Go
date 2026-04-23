package shared

import "context"

// UnitOfWork provides transactional boundaries for multi-aggregate operations.
// Implementations wrap database transactions.
type UnitOfWork interface {
	// Begin starts a new transaction and returns a context carrying it
	Begin(ctx context.Context) (context.Context, error)
	// Commit commits the current transaction
	Commit(ctx context.Context) error
	// Rollback rolls back the current transaction
	Rollback(ctx context.Context) error
}

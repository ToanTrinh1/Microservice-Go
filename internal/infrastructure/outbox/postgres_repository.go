package outbox

import (
	"context"
	"database/sql"
	"time"

	"github.com/gunk2/go-base/internal/infrastructure/persistence/postgres"
)

// PostgresOutboxRepository implements OutboxRepository using PostgreSQL
type PostgresOutboxRepository struct {
	db *sql.DB
}

// NewPostgresOutboxRepository creates a new PostgreSQL outbox repository
func NewPostgresOutboxRepository(db *sql.DB) *PostgresOutboxRepository {
	return &PostgresOutboxRepository{db: db}
}

// Save saves an outbox entry within a transaction
func (r *PostgresOutboxRepository) Save(ctx context.Context, tx *sql.Tx, entry *OutboxEntry) error {
	query := `
		INSERT INTO outbox (id, aggregate_type, aggregate_id, event_type, payload, status, retry_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := tx.ExecContext(ctx, query,
		entry.ID,
		entry.AggregateType,
		entry.AggregateID,
		entry.EventType,
		entry.Payload,
		entry.Status,
		entry.RetryCount,
		entry.CreatedAt,
	)
	return err
}

// SaveWithDB saves an outbox entry. If a UoW transaction is in the context, it participates
// in that transaction; otherwise uses the DB connection directly.
func (r *PostgresOutboxRepository) SaveWithDB(ctx context.Context, entry *OutboxEntry) error {
	query := `
		INSERT INTO outbox (id, aggregate_type, aggregate_id, event_type, payload, status, retry_count, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	args := []any{
		entry.ID, entry.AggregateType, entry.AggregateID, entry.EventType,
		entry.Payload, entry.Status, entry.RetryCount, entry.CreatedAt,
	}

	// If there's a transaction in context (from UoW), use it
	if tx, ok := postgres.TxFromContext(ctx); ok {
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	}
	_, err := r.db.ExecContext(ctx, query, args...)
	return err
}

// GetPending retrieves pending entries for processing
func (r *PostgresOutboxRepository) GetPending(ctx context.Context, limit int) ([]*OutboxEntry, error) {
	query := `
		SELECT id, aggregate_type, aggregate_id, event_type, payload, status, retry_count, created_at, published_at, error
		FROM outbox
		WHERE status = $1
		ORDER BY created_at ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED
	`
	rows, err := r.db.QueryContext(ctx, query, OutboxStatusPending, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*OutboxEntry
	for rows.Next() {
		entry := &OutboxEntry{}
		var publishedAt sql.NullTime
		var errorMsg sql.NullString

		err := rows.Scan(
			&entry.ID,
			&entry.AggregateType,
			&entry.AggregateID,
			&entry.EventType,
			&entry.Payload,
			&entry.Status,
			&entry.RetryCount,
			&entry.CreatedAt,
			&publishedAt,
			&errorMsg,
		)
		if err != nil {
			return nil, err
		}

		if publishedAt.Valid {
			entry.PublishedAt = &publishedAt.Time
		}
		if errorMsg.Valid {
			entry.Error = errorMsg.String
		}

		entries = append(entries, entry)
	}

	return entries, rows.Err()
}

// MarkPublished marks an entry as published
func (r *PostgresOutboxRepository) MarkPublished(ctx context.Context, id string) error {
	query := `
		UPDATE outbox
		SET status = $1, published_at = $2
		WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, query, OutboxStatusPublished, time.Now().UTC(), id)
	return err
}

// MarkFailed marks an entry as failed with an error message
func (r *PostgresOutboxRepository) MarkFailed(ctx context.Context, id string, errMsg string) error {
	query := `
		UPDATE outbox
		SET status = $1, error = $2
		WHERE id = $3
	`
	_, err := r.db.ExecContext(ctx, query, OutboxStatusFailed, errMsg, id)
	return err
}

// IncrementRetry increments the retry count
func (r *PostgresOutboxRepository) IncrementRetry(ctx context.Context, id string) error {
	query := `
		UPDATE outbox
		SET retry_count = retry_count + 1
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// DeleteOld deletes old published entries
func (r *PostgresOutboxRepository) DeleteOld(ctx context.Context, olderThan time.Duration) error {
	query := `
		DELETE FROM outbox
		WHERE status = $1 AND published_at < $2
	`
	cutoff := time.Now().Add(-olderThan)
	_, err := r.db.ExecContext(ctx, query, OutboxStatusPublished, cutoff)
	return err
}

// CreateOutboxTable creates the outbox table if it doesn't exist
const CreateOutboxTableSQL = `
CREATE TABLE IF NOT EXISTS outbox (
    id VARCHAR(36) PRIMARY KEY,
    aggregate_type VARCHAR(100) NOT NULL,
    aggregate_id VARCHAR(100) NOT NULL,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    retry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    published_at TIMESTAMP WITH TIME ZONE,
    error TEXT
);
CREATE INDEX IF NOT EXISTS idx_outbox_status_created ON outbox (status, created_at);
`

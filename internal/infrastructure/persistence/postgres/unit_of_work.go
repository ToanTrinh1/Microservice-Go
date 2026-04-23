package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gunk2/go-base/internal/domain/shared"
)

type txKey struct{}

// PostgresUnitOfWork implements shared.UnitOfWork using database/sql transactions
type PostgresUnitOfWork struct {
	db *sql.DB
}

// NewPostgresUnitOfWork creates a new PostgreSQL unit of work
func NewPostgresUnitOfWork(db *sql.DB) *PostgresUnitOfWork {
	return &PostgresUnitOfWork{db: db}
}

// Begin starts a new transaction and stores it in the context
func (u *PostgresUnitOfWork) Begin(ctx context.Context) (context.Context, error) {
	tx, err := u.db.BeginTx(ctx, nil)
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, txKey{}, tx), nil
}

// Commit commits the transaction stored in the context
func (u *PostgresUnitOfWork) Commit(ctx context.Context) error {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok {
		return errors.New("no transaction in context")
	}
	return tx.Commit()
}

// Rollback rolls back the transaction stored in the context
func (u *PostgresUnitOfWork) Rollback(ctx context.Context) error {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok {
		return errors.New("no transaction in context")
	}
	return tx.Rollback()
}

// TxFromContext extracts the *sql.Tx from context if present.
// Repositories should call this to participate in the UoW transaction.
func TxFromContext(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	return tx, ok
}

// Ensure PostgresUnitOfWork implements shared.UnitOfWork
var _ shared.UnitOfWork = (*PostgresUnitOfWork)(nil)

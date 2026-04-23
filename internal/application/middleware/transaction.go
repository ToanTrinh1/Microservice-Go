package middleware

import (
	"context"

	"github.com/gunk2/go-base/internal/application"
	"github.com/gunk2/go-base/internal/domain/shared"
)

// TransactionMiddleware wraps command execution in a UnitOfWork transaction.
// Begin → Execute → Commit on success / Rollback on error.
func TransactionMiddleware(uow shared.UnitOfWork) application.Middleware {
	return func(ctx context.Context, cmd interface{}, next func(ctx context.Context) (interface{}, error)) (interface{}, error) {
		txCtx, err := uow.Begin(ctx)
		if err != nil {
			return nil, err
		}

		result, err := next(txCtx)
		if err != nil {
			_ = uow.Rollback(txCtx)
			return nil, err
		}

		if err := uow.Commit(txCtx); err != nil {
			return nil, err
		}
		return result, nil
	}
}

package application

import (
	"context"
	"fmt"
)

// Command represents a command that modifies state
type Command interface{}

// Query represents a read-only query
type Query interface{}

// CommandHandler handles a specific command type
type CommandHandler[C Command, R any] interface {
	Execute(ctx context.Context, cmd C) (R, error)
}

// QueryHandler handles a specific query type
type QueryHandler[Q Query, R any] interface {
	Execute(ctx context.Context, query Q) (R, error)
}

// Middleware wraps handler execution for cross-cutting concerns
type Middleware func(ctx context.Context, cmd interface{}, next func(ctx context.Context) (interface{}, error)) (interface{}, error)

// Bus dispatches commands and queries to their handlers
type Bus struct {
	middlewares []Middleware
}

// NewBus creates a new command/query bus
func NewBus(middlewares ...Middleware) *Bus {
	return &Bus{middlewares: middlewares}
}

// Dispatch executes a handler with middleware chain
func Dispatch[R any](b *Bus, ctx context.Context, cmd interface{}, handler func(ctx context.Context) (R, error)) (R, error) {
	var zero R

	// Build middleware chain
	final := func(ctx context.Context) (interface{}, error) {
		return handler(ctx)
	}

	chain := final
	for i := len(b.middlewares) - 1; i >= 0; i-- {
		mw := b.middlewares[i]
		next := chain
		chain = func(ctx context.Context) (interface{}, error) {
			return mw(ctx, cmd, next)
		}
	}

	result, err := chain(ctx)
	if err != nil {
		return zero, err
	}

	if result == nil {
		return zero, nil
	}

	typed, ok := result.(R)
	if !ok {
		return zero, fmt.Errorf("unexpected result type: %T", result)
	}
	return typed, nil
}

package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gunk2/go-base/internal/application"
	"go.uber.org/zap"
)

// LoggingMiddleware logs command type, duration, and success/failure.
func LoggingMiddleware(logger *zap.Logger) application.Middleware {
	return func(ctx context.Context, cmd interface{}, next func(ctx context.Context) (interface{}, error)) (interface{}, error) {
		cmdType := fmt.Sprintf("%T", cmd)
		start := time.Now()

		result, err := next(ctx)

		duration := time.Since(start)
		if err != nil {
			logger.Warn("Command failed",
				zap.String("command", cmdType),
				zap.Duration("duration", duration),
				zap.Error(err),
			)
		} else {
			logger.Info("Command succeeded",
				zap.String("command", cmdType),
				zap.Duration("duration", duration),
			)
		}

		return result, err
	}
}

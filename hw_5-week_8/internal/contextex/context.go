package contextex

import (
	"context"
	"log/slog"
)

type ctxRequestID struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxRequestID{}, id)
}

func RequestID(ctx context.Context) string {
	id, ok := ctx.Value(ctxRequestID{}).(string)
	if !ok {
		return ""
	}
	return id
}

type ctxLogger struct{}

func WithLogger(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxLogger{}, l)
}

func Logger(ctx context.Context) (*slog.Logger, bool) {
	l, ok := ctx.Value(ctxLogger{}).(*slog.Logger)
	if !ok || l == nil {
		return nil, false
	}
	return l, true
}

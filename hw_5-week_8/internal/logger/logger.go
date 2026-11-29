package logger

import (
	"context"
	"log/slog"
	"os"

	"hw5/internal/contextex"
)

var defaultLogger = slog.New(
	slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}),
)

func With(ctx context.Context, args ...any) context.Context {
	l := fromContext(ctx)
	return contextex.WithLogger(ctx, l.With(args...))
}

func Info(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).InfoContext(ctx, msg, args...)
}

func Error(ctx context.Context, msg string, args ...any) {
	fromContext(ctx).ErrorContext(ctx, msg, args...)
}

func fromContext(ctx context.Context) *slog.Logger {
	l, ok := contextex.Logger(ctx)
	if !ok {
		return defaultLogger
	}
	return l
}

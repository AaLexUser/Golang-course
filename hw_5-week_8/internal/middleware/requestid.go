package middleware

import (
	"log/slog"
	"net/http"
	"uuid"

	"hw5/internal/contextex"
	"hw5/internal/logger"
)

const RequestIDHeader = "X-Request-ID"

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.NewV7().String()
		}

		ctx := contextex.WithRequestID(r.Context(), requestID)
		ctx = logger.With(ctx, slog.String("request_id", requestID))

		w.Header().Set(RequestIDHeader, requestID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/require"
	"hw5/internal/contextex"
	"hw5/internal/logger"
)

func newTestLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func decodeLogLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()

	raw := strings.TrimSpace(buf.String())
	if raw == "" {
		return nil
	}

	lines := strings.Split(raw, "\n")
	entries := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry))
		entries = append(entries, entry)
	}
	return entries
}

func TestRequestIDMiddleware(t *testing.T) {
	t.Parallel()

	t.Run("generates uuid v7 and attaches to context and logger", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		var ctxReqID string

		h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctxReqID = contextex.RequestID(r.Context())
			logger.Info(r.Context(), "inside handler")
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req = req.WithContext(contextex.WithLogger(req.Context(), newTestLogger(&buf)))
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		require.NotEmpty(t, ctxReqID)
		parsed, err := uuid.Parse(ctxReqID)
		require.NoError(t, err)
		require.Equal(t, byte(7), parsed[6]>>4)
		require.Equal(t, ctxReqID, rec.Header().Get(RequestIDHeader))

		entries := decodeLogLines(t, &buf)
		require.Len(t, entries, 1)
		require.Equal(t, ctxReqID, entries[0]["request_id"])
		require.Equal(t, "inside handler", entries[0]["msg"])
	})

	t.Run("preserves incoming X-Request-ID header", func(t *testing.T) {
		t.Parallel()

		var buf bytes.Buffer
		const customID = "custom-req-123"

		h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Info(r.Context(), "inside handler")
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(RequestIDHeader, customID)
		req = req.WithContext(contextex.WithLogger(req.Context(), newTestLogger(&buf)))
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, req)

		require.Equal(t, customID, rec.Header().Get(RequestIDHeader))
		entries := decodeLogLines(t, &buf)
		require.Len(t, entries, 1)
		require.Equal(t, customID, entries[0]["request_id"])
	})
}

func TestLoggingMiddleware(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	h := RequestID(Logging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(5 * time.Millisecond)
		w.WriteHeader(http.StatusNotFound)
	})))

	req := httptest.NewRequest(http.MethodGet, "/users/unknown", nil)
	req = req.WithContext(contextex.WithLogger(req.Context(), newTestLogger(&buf)))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)

	entries := decodeLogLines(t, &buf)
	require.Len(t, entries, 1)

	entry := entries[0]
	require.Equal(t, "http request", entry["msg"])
	require.Equal(t, http.MethodGet, entry["method"])
	require.Equal(t, "/users/unknown", entry["path"])
	require.Equal(t, float64(http.StatusNotFound), entry["status"])
	require.GreaterOrEqual(t, entry["duration_ms"].(float64), float64(5))
	require.NotEmpty(t, entry["request_id"])
}

func TestRecoverMiddleware(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	h := RequestID(Logging(Recover(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	}))))

	req := httptest.NewRequest(http.MethodPost, "/panic", nil)
	req = req.WithContext(contextex.WithLogger(req.Context(), newTestLogger(&buf)))
	rec := httptest.NewRecorder()

	require.NotPanics(t, func() {
		h.ServeHTTP(rec, req)
	})

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.JSONEq(t, `{"error":"internal server error"}`, rec.Body.String())

	entries := decodeLogLines(t, &buf)
	require.Len(t, entries, 2)

	panicEntry := entries[0]
	require.Equal(t, "panic recovered", panicEntry["msg"])
	require.Equal(t, "boom", panicEntry["panic"])
	require.NotEmpty(t, panicEntry["stack"])
	require.NotEmpty(t, panicEntry["request_id"])

	reqEntry := entries[1]
	require.Equal(t, "http request", reqEntry["msg"])
	require.Equal(t, http.MethodPost, reqEntry["method"])
	require.Equal(t, "/panic", reqEntry["path"])
	require.Equal(t, float64(http.StatusInternalServerError), reqEntry["status"])
	require.Equal(t, panicEntry["request_id"], reqEntry["request_id"])
}

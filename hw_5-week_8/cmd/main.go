package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"hw5/internal/handler"
	"hw5/internal/logger"
	"hw5/internal/service"
)

const (
	defaultAddr       = ":8080"
	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 5 * time.Second
)

func resolveAddr() string {
	var portFlag string
	flag.StringVar(&portFlag, "port", "", "port or address to listen on (e.g. 8080 or :8080)")
	flag.Parse()

	if portFlag != "" {
		return normalizeAddr(portFlag)
	}
	if port, ok := os.LookupEnv("PORT"); ok && port != "" {
		return normalizeAddr(port)
	}
	if addr, ok := os.LookupEnv("HTTP_ADDR"); ok && addr != "" {
		return normalizeAddr(addr)
	}
	return defaultAddr
}

func normalizeAddr(v string) string {
	if strings.Contains(v, ":") {
		return v
	}
	return ":" + v
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	addr := resolveAddr()
	userService := service.NewInMemoryUserService()
	router := handler.NewRouter(userService)

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info(ctx, "server is listening", slog.String("addr", addr))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			logger.Error(ctx, "server failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info(ctx, "shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error(context.Background(), "graceful shutdown failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}
}

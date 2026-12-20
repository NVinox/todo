package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"todo/internal/config"
	"todo/internal/logger"
	"todo/internal/storage"
)

func main() {
	ctx := context.Background()
	pool, err := storage.PostgresConnect(ctx)

	logger.Init()

	if err != nil {
		slog.Error("Error to connect to Postgres", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("Success to connect to Postgres!")

	server := config.StartServer(pool)

	go func() {
		slog.Info("Server started on", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Listen error", "err", err)
			os.Exit(1)
		}
	}()

	signalCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)

	defer stop()
	<-signalCtx.Done()
	slog.Info("Shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Shutdown error", "err", err)
		os.Exit(1)
	}
	slog.Info("Server stopped")
}

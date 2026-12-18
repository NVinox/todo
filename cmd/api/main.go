package main

import (
	"context"
	"log"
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
	}
	defer pool.Close()
	log.Println("Success to connect to Postgres!")

	server := config.StartServer(pool)

	go func() {
		slog.Info("Server started on", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Listen error", "err", err)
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
	}
	slog.Info("Server stopped")
}

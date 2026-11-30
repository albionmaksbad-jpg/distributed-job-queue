package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/albionmaksbad-jpg/distributed-job-queue/internal/api"
	"github.com/albionmaksbad-jpg/distributed-job-queue/internal/storage"
)

func main() {
	addr := os.Getenv("api_addr")
	if addr == "" {
		addr = ":8080"
	}
	dsn := os.Getenv("database_url")
	if dsn == "" {
		dsn = "postgres://jobs:jobs@localhost:5432/jobs?sslmode=disable"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	dbctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	store, err := storage.Open(dbctx, dsn)
	cancel()
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	mux := http.NewServeMux()
	mux.Handle("/", api.NewHandler(store))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutctx); err != nil {
			slog.Error("shutdown failed", "error", err)
		}
	}()

	slog.Info("api listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("api failed", "error", err)
		os.Exit(1)
	}
}

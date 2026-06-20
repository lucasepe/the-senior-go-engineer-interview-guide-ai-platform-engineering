// Command server runs the local RAG capstone.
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

	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/app"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/embed"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/httpapi"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/model"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/quota"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("capstone stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	embedder, err := embed.NewHashing(128)
	if err != nil {
		return err
	}
	limiter, err := quota.New(2)
	if err != nil {
		return err
	}
	service, err := app.New(
		embedder,
		store.NewMemory(),
		model.Extractive{},
		limiter,
		80,
		20,
	)
	if err != nil {
		return err
	}
	api := httpapi.New(service, logger)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("capstone listening", "address", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	api.SetReady(false)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}

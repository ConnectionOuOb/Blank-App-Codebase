package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/compute"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/config"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/httpapi"
	"github.com/ConnectionOuOb/Blank-App-Codebase/backend/internal/scene"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("config", "err", err.Error())
		os.Exit(1)
	}

	store := scene.NewStore(cfg.DataDir)
	if err := store.Load(); err != nil {
		logger.Error("load scene", "err", err.Error())
		os.Exit(1)
	}

	client := compute.NewClient(cfg.ComputeURL, cfg.ComputeToken, cfg.ComputeTimeout)
	if _, ok := store.Get(); !ok {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ComputeTimeout)
		seed, seedErr := client.Compute(ctx, compute.FieldRequest{Resolution: 12, Frequency: 1.2, Phase: 0})
		cancel()
		if seedErr != nil {
			logger.Error("seed scene", "err", seedErr.Error())
		} else if err := store.Put(seed); err != nil {
			logger.Error("store seed", "err", err.Error())
			os.Exit(1)
		}
	}

	api := httpapi.New(cfg, store, client, logger)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	go func() {
		logger.Info("api listen", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("listen", "err", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}

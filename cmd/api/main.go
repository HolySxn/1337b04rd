package main

import (
	"context"
	httpServer "imgBoard/internal/adapter/handler/http"
	"imgBoard/internal/config"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"
)

func main() {
	ctx := context.Background()

	cfg := config.GetConfig()
	dep, err := config.NewDependencies(
		ctx,
		config.WithPosgres(
			cfg.Postgres.User,
			cfg.Postgres.Pass,
			cfg.Postgres.Host,
			cfg.Postgres.Port,
			cfg.Postgres.Name,
		),
		config.WithLogger(cfg.LogLvl),
	)

	if err != nil {
		slog.Error("Unable to initialize dependencies", "error", err)
		return
	}

	defer dep.Close()

	run(ctx, cfg)
}

func run(ctx context.Context, cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	addr := ":" + cfg.Port
	srv := httpServer.NewServer()

	httpServer := &http.Server{
		Addr:    addr,
		Handler: srv,
	}

	go func() {
		slog.Info("listening", "addr", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Info("error listening and serving", "error", err)
		}
	}()

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<- ctx.Done()
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Info("error shutting down http server", "error", err)
		}
	}()
	wg.Wait()
}

package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	rickandmorty "imgBoard/internal/adapter/Rick-and-Morty"
	httpServer "imgBoard/internal/adapter/http"
	"imgBoard/internal/adapter/http/handlers"
	pgAdapter "imgBoard/internal/adapter/repository/postgres"
	s3storage "imgBoard/internal/adapter/s3"
	"imgBoard/internal/config"
	"imgBoard/internal/core/service"
)

func printHelp() {
	msg := `hacker board

Usage:
  1337b04rd [--port <N>]  
  1337b04rd --help

Options:
  --help       Show this screen.
  --port N     Port number.`

	fmt.Println(msg)
	os.Exit(0)
}

func main() {
	port := flag.String("port", "", "Port number to run the server on")
	help := flag.Bool("help", false, "Display help information")
	flag.Parse()

	if *help {
		printHelp()
	}

	ctx := context.Background()
	cfg := config.GetConfig()
	if *port != "" {
		cfg.Port = *port
	}

	deps, err := config.NewDependencies(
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

	defer deps.Close()

	rickAndMortyService := rickandmorty.NewRickAndMortyService(deps.Logger)
	s3storage := s3storage.NewS3(deps.Logger, "./web/static/storage")

	sessionRepo := pgAdapter.NewPG(deps.Postgres, deps.Logger)
	characterPicker := service.NewCharacterPicker(826)
	sessionService := service.NewSessionService(deps.Logger, sessionRepo, rickAndMortyService, characterPicker)

	postRepo := pgAdapter.NewPostPG(deps.Postgres, deps.Logger)
	postService := service.NewPostService(deps.Logger, postRepo, s3storage)

	commentRepo := pgAdapter.NewCommentPG(deps.Postgres, deps.Logger)
	commentService := service.NewCommentService(commentRepo, s3storage, deps.Logger)

	board := handlers.NewBoardHandler(deps.Logger, sessionService, postService, commentService)

	srv := httpServer.NewServer(deps.Logger, cfg.Secret, board)

	archiver := &service.Archiver{
		PostRepo: postRepo,
		Logger:   deps.Logger,
	}

	go archiver.Start(ctx)

	run(ctx, cfg, srv)
}

func run(ctx context.Context, cfg *config.Config, srv http.Handler) {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	addr := ":" + cfg.Port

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
		<-ctx.Done()
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Info("error shutting down http server", "error", err)
		}
	}()
	wg.Wait()
}

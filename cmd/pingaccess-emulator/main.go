package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pingaccess-emulator/internal/emulator"
)

func main() {
	address := flag.String("addr", envOr("PINGACCESS_EMULATOR_ADDR", ":9000"), "HTTP listen address")
	contextPath := flag.String("context", envOr("PINGACCESS_CONTEXT", emulator.DefaultContextPath), "PingAccess Admin API context path")
	version := flag.String("version", envOr("PINGACCESS_EMULATOR_VERSION", emulator.DefaultVersion), "emulated PingAccess version")
	username := flag.String("username", os.Getenv("PINGACCESS_EMULATOR_USERNAME"), "optional Basic Auth username")
	password := flag.String("password", os.Getenv("PINGACCESS_EMULATOR_PASSWORD"), "optional Basic Auth password")
	seedPath := flag.String("seed", os.Getenv("PINGACCESS_EMULATOR_SEED"), "optional JSON seed file")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	handler := emulator.New(emulator.Options{
		ContextPath: *contextPath,
		Version:     *version,
		Username:    *username,
		Password:    *password,
		Logger:      logger,
	})
	if *seedPath != "" {
		seed, err := os.Open(*seedPath)
		if err != nil {
			logger.Error("unable to open seed file", "path", *seedPath, "error", err)
			os.Exit(1)
		}
		if err := handler.LoadSeed(seed); err != nil {
			seed.Close()
			logger.Error("unable to load seed file", "path", *seedPath, "error", err)
			os.Exit(1)
		}
		seed.Close()
	}
	server := &http.Server{
		Addr:              *address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("PingAccess emulator listening", "address", *address, "context", handler.ContextPath(), "version", *version)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	shutdown, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-shutdown.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

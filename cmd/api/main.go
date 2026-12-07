package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go-clean-api/internal/bootstrap"
	"go-clean-api/internal/infrastructure/logger"
)

func main() {
	log := logger.New()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := bootstrap.Run(ctx, log); err != nil {
		log.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

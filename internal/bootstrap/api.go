package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"go-clean-api/internal/api/handler"
	"go-clean-api/internal/api/router"
	"go-clean-api/internal/application/service"
	"go-clean-api/internal/infrastructure/config"
	"go-clean-api/internal/persistence/database"
	"go-clean-api/internal/persistence/repository"

	"github.com/gin-gonic/gin"
)

func Run(ctx context.Context, log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	db, err := database.OpenMySQL(startup, cfg)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()

	gin.SetMode(cfg.GinMode)
	tasks := handler.NewTask(service.NewTask(repository.NewTask(db)), log)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router.New(tasks, db, log),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("starting HTTP server", "addr", cfg.Addr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdown, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.Join(err, server.Close())
		}
		if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

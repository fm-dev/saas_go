package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"saas-go/internal/api/graphqlapi"
	"saas-go/internal/api/handler"
	"saas-go/internal/api/router"
	"saas-go/internal/application/service/mutations"
	"saas-go/internal/application/service/queries"
	"saas-go/internal/infrastructure/config"
	"saas-go/internal/infrastructure/logger"
	persistencecontext "saas-go/internal/persistence/context"
	"saas-go/internal/persistence/repository"

	"github.com/gin-gonic/gin"
)

func Run(ctx context.Context, log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	startup, cancel := context.WithTimeout(ctx, 5*time.Second)
	dbContext, err := persistencecontext.Open(startup, cfg)
	cancel()
	if err != nil {
		return err
	}
	db := dbContext.DB
	defer db.Close()

	gin.SetMode(cfg.GinMode)
	userRepo := repository.NewUser(dbContext.ORM)
	menuRepo := repository.NewMenu(dbContext.ORM)
	graphql, err := graphqlapi.New(&graphqlapi.Resolver{
		UserQueries: queries.NewUser(userRepo), UserMutations: mutations.NewUser(userRepo),
		MenuQueries: menuRepo, MenuMutations: mutations.NewMenu(menuRepo),
		RoleMutations: mutations.NewRole(repository.NewRole(dbContext.ORM)), Log: log,
		UserRoleAdminToken: cfg.UserRoleAdminToken,
	})
	if err != nil {
		return err
	}
	accessFiles := logger.NewAccessFiles(cfg.LogSuccessPath, cfg.LogErrorPath)
	accessLog := handler.AccessLog(accessFiles, log, cfg.ServiceVersion, cfg.ServiceEnvironment)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router.New(graphql, db, log, accessLog),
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

package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"saas-go/internal/infrastructure/config"
	persistencecontext "saas-go/internal/persistence/context"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
	log.Print("users migration completed")
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	dbContext, err := persistencecontext.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer dbContext.DB.Close()

	if _, err := dbContext.DB.ExecContext(ctx, dbContext.Users.CreateTableSQL()); err != nil {
		return fmt.Errorf("create users table: %w", err)
	}
	return nil
}

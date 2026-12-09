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
	log.Print("schema migration completed")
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

	tables := []struct {
		name string
		sql  string
	}{
		{"roles", dbContext.Roles.CreateTableSQL()},
		{"parent_menus", dbContext.ParentMenus.CreateTableSQL()},
		{"users", dbContext.Users.CreateTableSQL()},
		{"role_parent_menus", dbContext.RoleParentMenus.CreateTableSQL()},
		{"sub_menus", dbContext.SubMenus.CreateTableSQL()},
	}
	for _, table := range tables {
		if _, err := dbContext.DB.ExecContext(ctx, table.sql); err != nil {
			return fmt.Errorf("create %s table: %w", table.name, err)
		}
	}
	return nil
}

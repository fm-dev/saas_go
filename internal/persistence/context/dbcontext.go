package context

import (
	"context"
	"database/sql"
	"fmt"

	"saas-go/internal/infrastructure/config"
	"saas-go/internal/persistence/configuration"
	"saas-go/internal/persistence/database"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type DbContext struct {
	DB              *sql.DB
	ORM             *gorm.DB
	Users           configuration.UsersConfiguration
	Roles           configuration.RolesConfiguration
	ParentMenus     configuration.ParentMenusConfiguration
	RoleParentMenus configuration.RoleParentMenusConfiguration
	SubMenus        configuration.SubMenusConfiguration
}

func Open(ctx context.Context, cfg config.Config) (*DbContext, error) {
	db, err := database.OpenMySQL(ctx, cfg)
	if err != nil {
		return nil, err
	}
	orm, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{
		DisableAutomaticPing: true,
		TranslateError:       true,
		Logger:               gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize GORM: %w", err)
	}
	return &DbContext{DB: db, ORM: orm}, nil
}

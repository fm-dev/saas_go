package configuration

import (
	"time"

	"saas-go/internal/domain/entity"
)

type ParentMenusConfiguration struct{}

type ParentMenuModel struct {
	ID        uint64    `db:"id" ddl:"BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"`
	MenuCode  string    `db:"menu_code" ddl:"VARCHAR(50) NOT NULL"`
	MenuName  string    `db:"menu_name" ddl:"VARCHAR(100) NOT NULL"`
	Icon      *string   `db:"icon" ddl:"VARCHAR(100) DEFAULT NULL"`
	SortOrder int32     `db:"sort_order" ddl:"INT NOT NULL DEFAULT 0"`
	IsActive  bool      `db:"is_active" ddl:"BOOLEAN NOT NULL DEFAULT TRUE"`
	CreatedAt time.Time `db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP" gorm:"autoCreateTime:false;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `db:"updated_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" gorm:"autoUpdateTime:false;default:CURRENT_TIMESTAMP"`
}

var _ = ParentMenuModel(entity.ParentMenu{})

func (ParentMenuModel) TableName() string {
	return "parent_menus"
}

func (ParentMenusConfiguration) CreateTableSQL() string {
	return createTableSQL(ParentMenuModel{},
		"UNIQUE KEY `menu_code` (`menu_code`)",
	)
}

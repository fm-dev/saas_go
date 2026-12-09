package configuration

import (
	"time"

	"saas-go/internal/domain/entity"
)

type SubMenusConfiguration struct{}

type SubMenuModel struct {
	ID           uint64    `db:"id" ddl:"BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"`
	ParentMenuID uint64    `db:"parent_menu_id" ddl:"BIGINT UNSIGNED NOT NULL"`
	MenuCode     string    `db:"menu_code" ddl:"VARCHAR(50) NOT NULL"`
	MenuName     string    `db:"menu_name" ddl:"VARCHAR(100) NOT NULL"`
	Path         string    `db:"path" ddl:"VARCHAR(255) NOT NULL"`
	Icon         *string   `db:"icon" ddl:"VARCHAR(100) DEFAULT NULL"`
	SortOrder    int32     `db:"sort_order" ddl:"INT NOT NULL DEFAULT 0"`
	IsActive     bool      `db:"is_active" ddl:"BOOLEAN NOT NULL DEFAULT TRUE"`
	CreatedAt    time.Time `db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP" gorm:"autoCreateTime:false;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `db:"updated_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" gorm:"autoUpdateTime:false;default:CURRENT_TIMESTAMP"`
}

var _ = SubMenuModel(entity.SubMenu{})

func (SubMenuModel) TableName() string {
	return "sub_menus"
}

func (SubMenusConfiguration) CreateTableSQL() string {
	return createTableSQL(SubMenuModel{},
		"KEY `idx_sub_menu_parent` (`parent_menu_id`, `is_active`, `sort_order`)",
		"UNIQUE KEY `menu_code` (`menu_code`)",
	)
}

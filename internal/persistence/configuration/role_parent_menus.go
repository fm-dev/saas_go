package configuration

import (
	"time"

	"saas-go/internal/domain/entity"
)

type RoleParentMenusConfiguration struct{}

type RoleParentMenuModel struct {
	ID           uint64    `db:"id" ddl:"BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"`
	RoleID       uint64    `db:"role_id" ddl:"BIGINT UNSIGNED NOT NULL"`
	ParentMenuID uint64    `db:"parent_menu_id" ddl:"BIGINT UNSIGNED NOT NULL"`
	CreatedAt    time.Time `db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP" gorm:"autoCreateTime:false;default:CURRENT_TIMESTAMP"`
}

var _ = RoleParentMenuModel(entity.RoleParentMenu{})

func (RoleParentMenuModel) TableName() string {
	return "role_parent_menus"
}

func (RoleParentMenusConfiguration) CreateTableSQL() string {
	return createTableSQL(RoleParentMenuModel{})
}

package configuration

import (
	"time"

	"saas-go/internal/domain/entity"
)

type RolesConfiguration struct{}

type RoleModel struct {
	ID          uint64    `db:"id" ddl:"BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"`
	RoleCode    string    `db:"role_code" ddl:"VARCHAR(50) NOT NULL"`
	RoleName    string    `db:"role_name" ddl:"VARCHAR(100) NOT NULL"`
	Description *string   `db:"description" ddl:"VARCHAR(255) DEFAULT NULL"`
	IsActive    bool      `db:"is_active" ddl:"BOOLEAN NOT NULL DEFAULT TRUE"`
	CreatedAt   time.Time `db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP" gorm:"autoCreateTime:false;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `db:"updated_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP" gorm:"autoUpdateTime:false;default:CURRENT_TIMESTAMP"`
}

var _ = RoleModel(entity.Role{})

func (RoleModel) TableName() string {
	return "roles"
}

func (RolesConfiguration) CreateTableSQL() string {
	return createTableSQL(RoleModel{},
		"UNIQUE KEY `role_code` (`role_code`)",
	)
}

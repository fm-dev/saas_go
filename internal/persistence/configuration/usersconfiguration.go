package configuration

import (
	"reflect"
	"strings"
	"time"

	"saas-go/internal/domain/entity"
)

type UsersConfiguration struct{}

// UserModel maps the fields of entity.User to MySQL columns.
type UserModel struct {
	ID           uint64     `db:"id" ddl:"BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY"`
	Username     string     `db:"username" ddl:"VARCHAR(50) NOT NULL"`
	FullName     string     `db:"full_name" ddl:"VARCHAR(150) NOT NULL"`
	Email        *string    `db:"email" ddl:"VARCHAR(150) DEFAULT NULL"`
	PasswordHash string     `db:"password_hash" ddl:"VARCHAR(255) NOT NULL"`
	PhoneNumber  *string    `db:"phone_number" ddl:"VARCHAR(20) DEFAULT NULL"`
	Role         string     `db:"role" ddl:"VARCHAR(20) NOT NULL DEFAULT 'user'"`
	IsActive     bool       `db:"is_active" ddl:"BOOLEAN NOT NULL DEFAULT TRUE"`
	CreatedAt    time.Time  `db:"created_at" ddl:"DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP" gorm:"autoCreateTime:false"`
	CreatedBy    *string    `db:"created_by" ddl:"VARCHAR(50) DEFAULT NULL"`
	UpdatedAt    *time.Time `db:"updated_at" ddl:"DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP" gorm:"autoUpdateTime:false"`
	UpdatedBy    *string    `db:"updated_by" ddl:"VARCHAR(50) DEFAULT NULL"`
	DeletedAt    *time.Time `db:"deleted_at" ddl:"DATETIME DEFAULT NULL"`
	DeletedBy    *string    `db:"deleted_by" ddl:"VARCHAR(50) DEFAULT NULL"`
	LastLoginAt  time.Time  `db:"lastLogin_at" ddl:"DATETIME NOT NULL" gorm:"column:lastLogin_at"`
}

// Verify at compile time that the persistence mapping matches the domain entity.
var _ = UserModel(entity.User{})

func (UserModel) TableName() string {
	return "users"
}

func (UsersConfiguration) CreateTableSQL() string {
	mapping := reflect.TypeFor[UserModel]()
	definitions := make([]string, 0, mapping.NumField()+2)
	for i := range mapping.NumField() {
		field := mapping.Field(i)
		definitions = append(definitions, "`"+field.Tag.Get("db")+"` "+field.Tag.Get("ddl"))
	}
	definitions = append(definitions,
		"UNIQUE KEY `username` (`username`)",
		"UNIQUE KEY `email` (`email`)",
	)

	return "CREATE TABLE IF NOT EXISTS `" + (UserModel{}).TableName() + "` (\n    " +
		strings.Join(definitions, ",\n    ") +
		"\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;"
}

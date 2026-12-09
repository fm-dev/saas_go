package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"saas-go/internal/application/dto"
	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"
	"saas-go/internal/persistence/configuration"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const userSummaryColumns = "users.id, users.username, users.full_name, CASE WHEN users.role_id IS NULL THEN users.role ELSE roles.role_code END AS role_code"
const userRoleJoin = "LEFT JOIN roles ON roles.id = users.role_id"

type User struct {
	db *gorm.DB
}

func NewUser(db *gorm.DB) *User {
	return &User{db: db}
}

func (r *User) FindActiveCredentials(ctx context.Context, username string) (dto.UserCredentials, error) {
	var credentials dto.UserCredentials
	err := r.db.WithContext(ctx).Model(&configuration.UserModel{}).
		Select("id", "password_hash").
		Where("username = ? AND is_active = ? AND deleted_at IS NULL", username, true).
		Take(&credentials).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserCredentials{}, domainerrors.ErrInvalidCredentials
	}
	return credentials, err
}

func (r *User) RecordLogin(ctx context.Context, credentials dto.UserCredentials) (dto.UserSummary, error) {
	var result dto.UserSummary
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var model configuration.UserModel
		err := tx.Select("id", "password_hash").Clauses(clause.Locking{Strength: "UPDATE"}).
			Take(&model, "id = ? AND is_active = ? AND deleted_at IS NULL", credentials.ID, true).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if model.PasswordHash != credentials.PasswordHash {
			return domainerrors.ErrInvalidCredentials
		}
		if err := tx.Model(&model).UpdateColumn("lastLogin_at", time.Now().UTC()).Error; err != nil {
			return err
		}
		return tx.Model(&configuration.UserModel{}).Select(userSummaryColumns).Joins(userRoleJoin).
			Where("users.id = ?", model.ID).Take(&result).Error
	})
	return result, err
}

func (r *User) Create(ctx context.Context, user entity.User) (dto.UserSummary, error) {
	model := configuration.UserModel(user)
	model.Role = "user"
	model.IsActive = true
	// The existing NOT NULL lastLogin_at column uses this sentinel until first login.
	model.LastLoginAt = time.Date(1000, time.January, 1, 0, 0, 0, 0, time.UTC)
	err := r.db.WithContext(ctx).
		Select("Username", "FullName", "Email", "PasswordHash", "Role", "IsActive", "LastLoginAt").
		Create(&model).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return dto.UserSummary{}, domainerrors.ErrUserExists
	}
	if err != nil {
		return dto.UserSummary{}, err
	}
	return dto.UserSummary{ID: model.ID, Username: model.Username, FullName: model.FullName, RoleCode: &model.Role}, nil
}

func (r *User) GetByID(ctx context.Context, id uint64) (dto.UserSummary, error) {
	var user dto.UserSummary
	err := r.db.WithContext(ctx).Model(&configuration.UserModel{}).
		Select(userSummaryColumns).Joins(userRoleJoin).
		Where("users.id = ? AND users.deleted_at IS NULL", id).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.UserSummary{}, domainerrors.ErrUserNotFound
	}
	return user, err
}

func (r *User) UpdateRole(ctx context.Context, id uint64, roleCode string) (dto.UserSummary, error) {
	var result dto.UserSummary
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lock := clause.Locking{Strength: "UPDATE"}
		var role configuration.RoleModel
		err := tx.Select("id", "role_code").Clauses(lock).
			Take(&role, "role_code = ? AND is_active = ?", roleCode, true).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrRoleNotFound
		}
		if err != nil {
			return err
		}

		var user configuration.UserModel
		err = tx.Select("id", "username", "full_name").Clauses(lock).
			Take(&user, "id = ? AND deleted_at IS NULL", id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrUserNotFound
		}
		if err != nil {
			return err
		}
		if err := tx.Model(&user).Update("role_id", role.ID).Error; err != nil {
			return err
		}
		result = dto.UserSummary{ID: user.ID, Username: user.Username, FullName: user.FullName, RoleCode: &role.RoleCode}
		return nil
	})
	return result, err
}

func (r *User) List(ctx context.Context, input dto.UserListInput) (dto.UserListResult, error) {
	offset := (input.Page - 1) * input.PageSize
	result := dto.UserListResult{Items: make([]dto.UserListItem, 0)}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Model(&configuration.UserModel{})
		if input.Status != nil {
			query = query.Where("is_active = ?", *input.Status)
		}
		if filter := strings.TrimSpace(input.Filter); filter != "" {
			escaped := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(filter)
			pattern := "%" + escaped + "%"
			query = query.Where("(username LIKE ? ESCAPE '!' OR email LIKE ? ESCAPE '!')", pattern, pattern)
		}
		if err := query.Session(&gorm.Session{}).Count(&result.Total).Error; err != nil {
			return err
		}
		if int64(offset) >= result.Total {
			return nil
		}
		return query.Select(userSummaryColumns + ", users.created_at, users.updated_at").Joins(userRoleJoin).
			Order("users.id").Limit(input.PageSize).Offset(offset).Find(&result.Items).Error
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	return result, err
}

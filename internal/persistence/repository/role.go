package repository

import (
	"context"
	"errors"

	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"
	"saas-go/internal/persistence/configuration"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Role struct {
	db *gorm.DB
}

func NewRole(db *gorm.DB) *Role {
	return &Role{db: db}
}

func (r *Role) Create(ctx context.Context, role entity.Role) (uint64, error) {
	model := configuration.RoleModel(role)
	err := r.db.WithContext(ctx).Create(&model).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return 0, domainerrors.ErrRoleCodeExists
	}
	return model.ID, err
}

func (r *Role) GrantParentMenu(ctx context.Context, grant entity.RoleParentMenu) (uint64, error) {
	model := configuration.RoleParentMenuModel(grant)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		lock := clause.Locking{Strength: "UPDATE"}
		// Serialize assignments for the same role on schemas without a unique pair index.
		var role configuration.RoleModel
		err := tx.Select("id").Clauses(lock).Take(&role, "id = ?", grant.RoleID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrRoleNotFound
		}
		if err != nil {
			return err
		}

		var parent configuration.ParentMenuModel
		err = tx.Select("id").Clauses(lock).Take(&parent, "id = ?", grant.ParentMenuID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrParentMenuNotFound
		}
		if err != nil {
			return err
		}

		var existing configuration.RoleParentMenuModel
		err = tx.Select("id").Clauses(lock).Take(&existing,
			"role_id = ? AND parent_menu_id = ?", grant.RoleID, grant.ParentMenuID).Error
		if err == nil {
			return domainerrors.ErrRoleGrantExists
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return tx.Create(&model).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return 0, domainerrors.ErrRoleGrantExists
	}
	return model.ID, err
}

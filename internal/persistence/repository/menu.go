package repository

import (
	"context"
	"database/sql"
	"errors"

	"saas-go/internal/application/dto"
	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"
	"saas-go/internal/persistence/configuration"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Menu struct {
	db *gorm.DB
}

func NewMenu(db *gorm.DB) *Menu {
	return &Menu{db: db}
}

func (r *Menu) ListParents(ctx context.Context) ([]dto.MenuResult, error) {
	menus := make([]dto.MenuResult, 0)
	err := r.db.WithContext(ctx).Model(&configuration.ParentMenuModel{}).
		Select("id", "menu_code", "menu_name", "icon", "sort_order", "is_active").
		Order("sort_order, id").Find(&menus).Error
	return menus, err
}

func (r *Menu) ListSubs(ctx context.Context, parentID uint64) ([]dto.MenuResult, error) {
	menus := make([]dto.MenuResult, 0)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var parent configuration.ParentMenuModel
		err := tx.Select("id").Take(&parent, "id = ?", parentID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrParentMenuNotFound
		}
		if err != nil {
			return err
		}
		return tx.Model(&configuration.SubMenuModel{}).
			Select("id", "parent_menu_id", "menu_code", "menu_name", "path", "icon", "sort_order", "is_active").
			Where("parent_menu_id = ?", parentID).
			Order("sort_order, id").Find(&menus).Error
	}, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	return menus, err
}

func (r *Menu) ListForUser(ctx context.Context, userID uint64) ([]dto.ParentMenuResult, error) {
	menus := make([]dto.ParentMenuResult, 0)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user struct {
			RoleID *uint64
		}
		err := tx.Table("users AS u").Select("r.id AS role_id").
			Joins("LEFT JOIN roles AS r ON r.is_active = ? AND (r.id = u.role_id OR (u.role_id IS NULL AND r.role_code = u.role))", true).
			Where("u.id = ? AND u.is_active = ? AND u.deleted_at IS NULL", userID, true).
			Take(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrMenuUserNotFound
		}
		if err != nil || user.RoleID == nil {
			return err
		}

		grants := tx.Table("role_parent_menus AS rpm").Select("1").
			Where("rpm.role_id = ? AND rpm.parent_menu_id = parent_menus.id", *user.RoleID)
		if err := tx.Model(&configuration.ParentMenuModel{}).
			Select("id", "menu_code", "menu_name", "icon", "sort_order", "is_active").
			Where("is_active = ? AND EXISTS (?)", true, grants).
			Order("sort_order, id").Find(&menus).Error; err != nil || len(menus) == 0 {
			return err
		}

		parentIDs := make([]uint64, 0, len(menus))
		for i := range menus {
			parentIDs = append(parentIDs, menus[i].ID)
			menus[i].SubMenus = []dto.MenuResult{}
		}
		var subMenus []dto.MenuResult
		if err := tx.Model(&configuration.SubMenuModel{}).
			Select("id", "parent_menu_id", "menu_code", "menu_name", "path", "icon", "sort_order", "is_active").
			Where("parent_menu_id IN ? AND is_active = ?", parentIDs, true).
			Order("sort_order, id").Find(&subMenus).Error; err != nil {
			return err
		}
		byParent := make(map[uint64][]dto.MenuResult, len(menus))
		for _, sub := range subMenus {
			byParent[sub.ParentMenuID] = append(byParent[sub.ParentMenuID], sub)
		}
		for i := range menus {
			menus[i].SubMenus = append(menus[i].SubMenus, byParent[menus[i].ID]...)
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	return menus, err
}

func (r *Menu) CreateParent(ctx context.Context, menu entity.ParentMenu) (uint64, error) {
	model := configuration.ParentMenuModel(menu)
	err := r.db.WithContext(ctx).Create(&model).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return 0, domainerrors.ErrMenuCodeExists
	}
	return model.ID, err
}

func (r *Menu) CreateSub(ctx context.Context, menu entity.SubMenu) (uint64, error) {
	model := configuration.SubMenuModel(menu)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var parent configuration.ParentMenuModel
		err := tx.Select("id").Clauses(clause.Locking{Strength: "UPDATE"}).Take(&parent, "id = ?", menu.ParentMenuID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainerrors.ErrParentMenuNotFound
		}
		if err != nil {
			return err
		}
		return tx.Create(&model).Error
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return 0, domainerrors.ErrMenuCodeExists
	}
	return model.ID, err
}

package mutations

import (
	"context"
	"strings"
	"unicode/utf8"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"
)

type Menu struct {
	repo ports.MenuWriteRepository
}

func NewMenu(repo ports.MenuWriteRepository) *Menu {
	return &Menu{repo: repo}
}

func (s *Menu) CreateParent(ctx context.Context, input dto.CreateMenuInput) (dto.MenuResult, error) {
	menu, err := normalizeMenu(input)
	if err != nil {
		return dto.MenuResult{}, err
	}
	menu.ID, err = s.repo.CreateParent(ctx, entity.ParentMenu{
		MenuCode: menu.MenuCode, MenuName: menu.MenuName, Icon: menu.Icon,
		SortOrder: menu.SortOrder, IsActive: menu.IsActive,
	})
	return menu, err
}

func (s *Menu) CreateSub(ctx context.Context, parentID uint64, input dto.CreateSubMenuInput) (dto.MenuResult, error) {
	menu, err := normalizeMenu(input.CreateMenuInput)
	if err != nil {
		return dto.MenuResult{}, err
	}
	menu.Path = strings.TrimSpace(input.Path)
	if menu.Path == "" || utf8.RuneCountInString(menu.Path) > 255 {
		return dto.MenuResult{}, domainerrors.ErrInvalidMenuPath
	}
	menu.ParentMenuID = parentID
	menu.ID, err = s.repo.CreateSub(ctx, entity.SubMenu{
		ParentMenuID: parentID, MenuCode: menu.MenuCode, MenuName: menu.MenuName,
		Path: menu.Path, Icon: menu.Icon, SortOrder: menu.SortOrder, IsActive: menu.IsActive,
	})
	return menu, err
}

func normalizeMenu(input dto.CreateMenuInput) (dto.MenuResult, error) {
	code := strings.TrimSpace(input.MenuCode)
	name := strings.TrimSpace(input.MenuName)
	if code == "" || utf8.RuneCountInString(code) > 50 || name == "" || utf8.RuneCountInString(name) > 100 {
		return dto.MenuResult{}, domainerrors.ErrInvalidMenuFields
	}
	var icon *string
	if input.Icon != nil {
		value := strings.TrimSpace(*input.Icon)
		if utf8.RuneCountInString(value) > 100 {
			return dto.MenuResult{}, domainerrors.ErrInvalidMenuIcon
		}
		icon = &value
	}
	return dto.MenuResult{
		MenuCode: code, MenuName: name, Icon: icon, SortOrder: input.SortOrder,
		IsActive: input.IsActive == nil || *input.IsActive,
	}, nil
}

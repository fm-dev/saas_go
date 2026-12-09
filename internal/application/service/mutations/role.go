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

type Role struct {
	repo ports.RoleWriteRepository
}

func NewRole(repo ports.RoleWriteRepository) *Role {
	return &Role{repo: repo}
}

func (s *Role) Create(ctx context.Context, input dto.CreateRoleInput) (dto.RoleResult, error) {
	code := strings.TrimSpace(input.RoleCode)
	name := strings.TrimSpace(input.RoleName)
	if code == "" || utf8.RuneCountInString(code) > 50 || name == "" || utf8.RuneCountInString(name) > 100 {
		return dto.RoleResult{}, domainerrors.ErrInvalidRoleFields
	}
	var description *string
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		if utf8.RuneCountInString(value) > 255 {
			return dto.RoleResult{}, domainerrors.ErrInvalidRoleDescription
		}
		description = &value
	}
	active := input.IsActive == nil || *input.IsActive
	id, err := s.repo.Create(ctx, entity.Role{
		RoleCode: code, RoleName: name, Description: description, IsActive: active,
	})
	return dto.RoleResult{ID: id, RoleCode: code, RoleName: name, Description: description, IsActive: active}, err
}

func (s *Role) GrantParentMenu(ctx context.Context, input dto.GrantParentMenuInput) (dto.GrantParentMenuResult, error) {
	if input.RoleID == 0 || input.ParentMenuID == 0 {
		return dto.GrantParentMenuResult{}, domainerrors.ErrInvalidRoleGrant
	}
	id, err := s.repo.GrantParentMenu(ctx, entity.RoleParentMenu{
		RoleID: input.RoleID, ParentMenuID: input.ParentMenuID,
	})
	return dto.GrantParentMenuResult{ID: id, GrantParentMenuInput: input}, err
}

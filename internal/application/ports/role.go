package ports

import (
	"context"

	"saas-go/internal/application/dto"
	"saas-go/internal/domain/entity"
)

type RoleMutations interface {
	Create(ctx context.Context, input dto.CreateRoleInput) (dto.RoleResult, error)
	GrantParentMenu(ctx context.Context, input dto.GrantParentMenuInput) (dto.GrantParentMenuResult, error)
}

type RoleWriteRepository interface {
	Create(ctx context.Context, role entity.Role) (uint64, error)
	GrantParentMenu(ctx context.Context, grant entity.RoleParentMenu) (uint64, error)
}

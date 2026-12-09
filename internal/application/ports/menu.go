package ports

import (
	"context"

	"saas-go/internal/application/dto"
	"saas-go/internal/domain/entity"
)

type MenuQueries interface {
	ListForUser(ctx context.Context, userID uint64) ([]dto.ParentMenuResult, error)
	ListParents(ctx context.Context) ([]dto.MenuResult, error)
	ListSubs(ctx context.Context, parentID uint64) ([]dto.MenuResult, error)
}

type MenuMutations interface {
	CreateParent(ctx context.Context, input dto.CreateMenuInput) (dto.MenuResult, error)
	CreateSub(ctx context.Context, parentID uint64, input dto.CreateSubMenuInput) (dto.MenuResult, error)
}

type MenuWriteRepository interface {
	CreateParent(ctx context.Context, menu entity.ParentMenu) (uint64, error)
	CreateSub(ctx context.Context, menu entity.SubMenu) (uint64, error)
}

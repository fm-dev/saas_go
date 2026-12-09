package ports

import (
	"context"

	"saas-go/internal/application/dto"
	"saas-go/internal/domain/entity"
)

type UserQueries interface {
	GetAllUserData(ctx context.Context, input dto.UserListInput) (dto.UserListResult, error)
	GetByID(ctx context.Context, id uint64) (dto.UserSummary, error)
}

type UserMutations interface {
	Register(ctx context.Context, input dto.RegisterUserInput) (dto.UserSummary, error)
	UpdateRole(ctx context.Context, id uint64, roleCode string) (dto.UserSummary, error)
}

type UserReadRepository interface {
	List(ctx context.Context, input dto.UserListInput) (dto.UserListResult, error)
	GetByID(ctx context.Context, id uint64) (dto.UserSummary, error)
}

type UserWriteRepository interface {
	Create(ctx context.Context, user entity.User) (dto.UserSummary, error)
	UpdateRole(ctx context.Context, id uint64, roleCode string) (dto.UserSummary, error)
}

package queries

import (
	"context"

	"saas-go/internal/application/dto"
	"saas-go/internal/application/ports"
)

type User struct {
	repo ports.UserReadRepository
}

func NewUser(repo ports.UserReadRepository) *User {
	return &User{repo: repo}
}

func (q *User) GetAllUserData(ctx context.Context, input dto.UserListInput) (dto.UserListResult, error) {
	return q.repo.List(ctx, input)
}

func (q *User) GetByID(ctx context.Context, id uint64) (dto.UserSummary, error) {
	return q.repo.GetByID(ctx, id)
}

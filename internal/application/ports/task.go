package ports

import (
	"context"

	"go-clean-api/internal/domain/entity"
)

type TaskRepository interface {
	Create(context.Context, entity.Task) (entity.Task, error)
	List(context.Context, int, int) ([]entity.Task, error)
	Get(context.Context, int64) (entity.Task, error)
	Update(context.Context, entity.Task) (entity.Task, error)
	Delete(context.Context, int64) error
}

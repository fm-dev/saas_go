package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"go-clean-api/internal/application/dto"
	"go-clean-api/internal/application/ports"
	"go-clean-api/internal/domain/entity"
	domainerrors "go-clean-api/internal/domain/errors"
)

type Task struct {
	repo ports.TaskRepository
}

func NewTask(repo ports.TaskRepository) *Task {
	return &Task{repo: repo}
}

func (s *Task) Create(ctx context.Context, input dto.TaskInput) (entity.Task, error) {
	task, err := taskFromInput(0, input)
	if err != nil {
		return entity.Task{}, err
	}
	return s.repo.Create(ctx, task)
}

func (s *Task) List(ctx context.Context, limit, offset int) ([]entity.Task, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Task) Get(ctx context.Context, id int64) (entity.Task, error) {
	return s.repo.Get(ctx, id)
}

func (s *Task) Update(ctx context.Context, id int64, input dto.TaskInput) (entity.Task, error) {
	task, err := taskFromInput(id, input)
	if err != nil {
		return entity.Task{}, err
	}
	return s.repo.Update(ctx, task)
}

func (s *Task) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func taskFromInput(id int64, input dto.TaskInput) (entity.Task, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return entity.Task{}, domainerrors.ErrInvalidTitle
	}
	return entity.Task{ID: id, Title: title, Completed: input.Completed}, nil
}

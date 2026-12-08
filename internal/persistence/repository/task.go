package repository

import (
	"context"
	"errors"

	"saas-go/internal/domain/entity"
	domainerrors "saas-go/internal/domain/errors"

	"gorm.io/gorm"
)

type Task struct {
	db *gorm.DB
}

func NewTask(db *gorm.DB) *Task {
	return &Task{db: db}
}

func (r *Task) Create(ctx context.Context, task entity.Task) (entity.Task, error) {
	err := r.db.WithContext(ctx).Table("tasks").Select("Title", "Completed").Create(&task).Error
	if err != nil {
		return entity.Task{}, err
	}
	return task, nil
}

func (r *Task) List(ctx context.Context, limit, offset int) ([]entity.Task, error) {
	tasks := make([]entity.Task, 0)
	err := r.db.WithContext(ctx).Table("tasks").Order("id").Limit(limit).Offset(offset).Find(&tasks).Error
	return tasks, err
}

func (r *Task) Get(ctx context.Context, id int64) (entity.Task, error) {
	var task entity.Task
	err := r.db.WithContext(ctx).Table("tasks").Where("id = ?", id).Take(&task).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return entity.Task{}, domainerrors.ErrNotFound
	}
	return task, err
}

func (r *Task) Update(ctx context.Context, task entity.Task) (entity.Task, error) {
	result := r.db.WithContext(ctx).Table("tasks").Where("id = ?", task.ID).
		Select("Title", "Completed").Updates(task)
	return task, checkAffected(result)
}

func (r *Task) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Table("tasks").Where("id = ?", id).Delete(&entity.Task{})
	return checkAffected(result)
}

func checkAffected(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

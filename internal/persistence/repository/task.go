package repository

import (
	"context"
	"database/sql"
	"errors"

	"go-clean-api/internal/domain/entity"
	domainerrors "go-clean-api/internal/domain/errors"
)

type Task struct {
	db *sql.DB
}

func NewTask(db *sql.DB) *Task {
	return &Task{db: db}
}

func (r *Task) Create(ctx context.Context, task entity.Task) (entity.Task, error) {
	result, err := r.db.ExecContext(ctx, "INSERT INTO tasks (title, completed) VALUES (?, ?)", task.Title, task.Completed)
	if err != nil {
		return entity.Task{}, err
	}
	task.ID, err = result.LastInsertId()
	return task, err
}

func (r *Task) List(ctx context.Context, limit, offset int) ([]entity.Task, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, completed FROM tasks ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]entity.Task, 0)
	for rows.Next() {
		var task entity.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Completed); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r *Task) Get(ctx context.Context, id int64) (entity.Task, error) {
	var task entity.Task
	err := r.db.QueryRowContext(ctx, "SELECT id, title, completed FROM tasks WHERE id = ?", id).
		Scan(&task.ID, &task.Title, &task.Completed)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.Task{}, domainerrors.ErrNotFound
	}
	return task, err
}

func (r *Task) Update(ctx context.Context, task entity.Task) (entity.Task, error) {
	result, err := r.db.ExecContext(ctx, "UPDATE tasks SET title = ?, completed = ? WHERE id = ?", task.Title, task.Completed, task.ID)
	return task, checkAffected(result, err)
}

func (r *Task) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM tasks WHERE id = ?", id)
	return checkAffected(result, err)
}

func checkAffected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

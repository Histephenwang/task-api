package repository

import "github.com/histephenwang/task-api/internal/domain"

type TaskRepository interface {
	Create(task *domain.Task) error
	GetByID(id string) (*domain.Task, error)
	List(query TaskListQuery) ([]*domain.Task, error)
	UpdateStatus(id, status string) error
	Update(task *domain.Task) error
	Delete(id string) error // 可选：软删除 or 硬删除
}

type TaskListQuery struct {
	Page int
	Size int
}

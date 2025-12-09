package service

import (
	"context"

	"github.com/histephenwang/task-api/internal/domain"
	"github.com/histephenwang/task-api/internal/domain/repository"
)

type TaskService interface {
	Create(ctx context.Context, task *domain.Task) (string, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id string) (*domain.Task, error)
}

type taskService struct {
	taskRepo repository.TaskRepository
}

func NewTaskService(taskRepo repository.TaskRepository) TaskService {
	return &taskService{taskRepo: taskRepo}
}

// todo 根据任务类型选择加入模块
func (s *taskService) Create(ctx context.Context, task *domain.Task) (string, error) {
	err := s.taskRepo.Create(task)
	if err != nil {
		return "", domain.ErrInternal
	}
	return task.ID, nil
}

func (s *taskService) Update(ctx context.Context, task *domain.Task) error {
	return nil
}

func (s *taskService) Delete(ctx context.Context, id string) (*domain.Task, error) {
	return nil, nil
}

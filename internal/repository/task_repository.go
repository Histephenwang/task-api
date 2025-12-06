package repository

import (
	"fmt"

	"github.com/histephenwang/task-api/internal/domain"
	"github.com/histephenwang/task-api/internal/domain/repository"
	"github.com/jmoiron/sqlx"
)

var _ repository.TaskRepository = (*taskRepository)(nil)

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) repository.TaskRepository {
	return &taskRepository{
		db: db,
	}
}

func (s *taskRepository) Create(task *domain.Task) error {
	const query = `
		INSERT INTO tasks (
			id, name, type, cron_expr, delay_sec, target,
			max_retry, timeout_sec, status
		) VALUES (
			:id, :name, :type, :cron_expr, :delay_sec, :target,
			:max_retry, :timeout_sec, :status
		)
	`
	_, err := s.db.NamedExec(query, task)
	return err
}

func (s *taskRepository) GetByID(id string) (*domain.Task, error) {
	const query = `SELECT * FROM tasks WHERE id = ? LIMIT 1`
	task := &domain.Task{}
	err := s.db.Get(task, query, id)
	if err != nil {
		return nil, fmt.Errorf("get task by id %s: %w", id, err)
	}
	return task, nil
}

func (s *taskRepository) List(query repository.TaskListQuery) ([]*domain.Task, error) {
	baseQuery := `SELECT * FROM tasks`
	var conditions []string
	var args []interface{}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + joinWithAnd(conditions)
	}

	limitClause := " LIMIT ? OFFSET ?"
	args = append(args, query.Size, (query.Page-1)*query.Size)

	fullQuery := baseQuery + whereClause + " ORDER BY created_at DESC" + limitClause

	tasks := make([]*domain.Task, 0)
	err := s.db.Select(&tasks, fullQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (s *taskRepository) UpdateStatus(id, status string) error {
	const query = `
		UPDATE tasks
		SET status = ?,
		    updated_at = NOW(3)
		WHERE id = ?
	`
	result, err := s.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("update task status %s: %w", id, err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task not found: %s", id)
	}
	return nil
}

func (s *taskRepository) Update(task *domain.Task) error {
	const query = `
		UPDATE tasks
			SET name = :name,
			type = :type,
			cron_expr = :cron_expr,
			delay_sec = :delay_sec,
			target = :target,
			max_retry = :max_retry,
			timeout_sec = :timeout_sec,
			status = :status,
			updated_at = :updated_at
		WHERE id = :id
	`
	_, err := s.db.NamedExec(query, task)
	return err
}

func (s *taskRepository) Delete(id string) error {
	const query = `DELETE FROM tasks WHERE id = ?`

	result, err := s.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("delete task by id %s: %w", id, err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("task not found: %s", id)
	}
	return nil
}

func joinWithAnd(conditions []string) string {
	if len(conditions) == 0 {
		return ""
	}
	result := conditions[0]
	for i := 1; i < len(conditions); i++ {
		result += " AND " + conditions[i]
	}
	return result
}

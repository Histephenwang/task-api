package domain

import "time"

const (
	TaskStatusPending = "pending"
	TaskStatusRunning = "running"
	TaskStatusSuccess = "success"
	TaskStatusFailed  = "failed"
)

const (
	CronTaskType    = "cron"
	DelayTaskType   = "delay"
	InstantTaskType = "instant"
)

func IsValidTaskType(t string) bool {
	switch t {
	case CronTaskType, DelayTaskType, InstantTaskType:
		return true
	default:
		return false
	}
}

func IsValidStatus(status string) bool {
	switch status {
	case TaskStatusPending, TaskStatusRunning, TaskStatusSuccess, TaskStatusFailed:
		return true
	default:
		return false
	}
}

// Task represents a scheduled task in the system.
type Task struct {
	ID         string    `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Type       string    `json:"type" db:"type"`
	CronExpr   *string   `json:"cron_expr,omitempty" db:"cron_expr"`
	DelaySec   *int64    `json:"delay_sec,omitempty" db:"delay_sec"`
	Target     string    `json:"target" db:"target"`
	MaxRetry   int       `json:"max_retry" db:"max_retry"`
	TimeoutSec int       `json:"timeout_sec" db:"timeout_sec"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/histephenwang/task-api/internal/service"
	"go.uber.org/zap"
)

type TaskHandler struct {
	logger  *zap.Logger
	service service.TaskService
}

func NewTaskHandler(logger *zap.Logger, taskSvc service.TaskService) *TaskHandler {
	return &TaskHandler{
		logger:  logger,
		service: taskSvc,
	}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("create task called")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status":"created"}`))
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	h.logger.Info("get task", zap.String("id", taskID))
	w.Write([]byte(`{"id":"` + taskID + `"}`))
}

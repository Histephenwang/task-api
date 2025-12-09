package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/histephenwang/task-api/internal/api"
	"github.com/histephenwang/task-api/internal/api/dto"
	"github.com/histephenwang/task-api/internal/domain"
	"github.com/histephenwang/task-api/internal/service"
	"github.com/robfig/cron/v3"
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
	var req dto.CreateTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSONErr(w, http.StatusBadRequest, err)
		return
	}
	svcReq := &domain.Task{
		Status: domain.TaskStatusPending,
	}
	if req.Name == "" {
		api.WriteJSONErr(w, http.StatusBadRequest, errors.New("name is required"))
		return
	}

	if len(req.Name) > 100 {
		api.WriteJSONErr(w, http.StatusBadRequest, errors.New("name is too long"))
		return
	}
	svcReq.Name = strings.TrimSpace(req.Name)

	if req.Type == "" {
		api.WriteJSONErr(w, http.StatusBadRequest, errors.New("name is too long"))
		return
	}

	if !domain.IsValidTaskType(req.Type) {
		api.WriteJSONErr(w, http.StatusBadRequest, errors.New("type is invalid"))
		return
	}
	svcReq.Type = req.Type

	if req.Type == domain.CronTaskType {
		if req.CronExpr == "" {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("cronExpr is required"))
			return
		}
		if _, err := cron.ParseStandard(req.CronExpr); err != nil {
			api.WriteJSONErr(w, http.StatusBadRequest, fmt.Errorf("cron expression is invalid: %s", err.Error()))
			return
		}
		svcReq.CronExpr = &req.CronExpr
	}

	if req.Type == domain.DelayTaskType {
		// 延迟时间决定于时间轮的槽位数量
		if req.DelaySec <= 1 || req.DelaySec > 3600 {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("delaySec is invalid"))
			return
		}
		svcReq.DelaySec = &req.DelaySec
	}

	if req.Type == domain.InstantTaskType {
		if req.Target == "" {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("target is required"))
			return
		}
		u, err := url.ParseRequestURI(req.Target)
		if err != nil {
			api.WriteJSONErr(w, http.StatusBadRequest, err)
			return
		}

		if u.Scheme != "http" && u.Scheme != "https" {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("scheme is invalid"))
			return
		}
		if u.Host == "" {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("URL missing host"))
			return
		}
		if req.MaxRetry < 1 || req.MaxRetry > 5 {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("maxRetry is invalid"))
			return
		}
		svcReq.MaxRetry = req.MaxRetry
		svcReq.Target = u.String()
	}
	if req.TimeoutSec > 0 {
		if req.TimeoutSec > 300 {
			api.WriteJSONErr(w, http.StatusBadRequest, errors.New("maxTimeoutSec is invalid, timeout seconds is too large"))
			return
		}
		svcReq.TimeoutSec = req.TimeoutSec
	}
	task, err := h.service.Create(r.Context(), svcReq)
	if err != nil {
		api.WriteJSONErr(w, http.StatusInternalServerError, err)
		return
	}
	api.WriteJSONOk(w, http.StatusCreated, task)
}

func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "id")
	h.logger.Info("get task", zap.String("id", taskID))
	w.Write([]byte(`{"id":"` + taskID + `"}`))
}

package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"saas-go/internal/application/service"
	"saas-go/internal/application/service/request"
	"saas-go/internal/application/service/response"
	domainerrors "saas-go/internal/domain/errors"

	"github.com/gin-gonic/gin"
)

type Task struct {
	service *service.Task
	log     *slog.Logger
}

func NewTask(service *service.Task, log *slog.Logger) *Task {
	return &Task{service: service, log: log}
}

func (h *Task) Create(c *gin.Context) {
	var body request.TaskBody
	if !bindBody(c, &body) {
		return
	}
	task, err := h.service.Create(c.Request.Context(), body.Input())
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/v1/tasks/%d", task.ID))
	response.Data(c, http.StatusCreated, response.FromTask(task))
}

func (h *Task) List(c *gin.Context) {
	var page request.TaskPage
	if err := c.ShouldBindQuery(&page); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_PAGINATION", "limit must be between 1 and 100 and offset must be non-negative")
		return
	}
	tasks, err := h.service.List(c.Request.Context(), page.Limit, page.Offset)
	if err != nil {
		h.handleError(c, err)
		return
	}
	items := make([]response.Task, 0, len(tasks))
	for _, task := range tasks {
		items = append(items, response.FromTask(task))
	}
	response.Data(c, http.StatusOK, items)
}

func (h *Task) Get(c *gin.Context) {
	id, ok := bindID(c)
	if !ok {
		return
	}
	task, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Data(c, http.StatusOK, response.FromTask(task))
}

func (h *Task) Update(c *gin.Context) {
	id, ok := bindID(c)
	if !ok {
		return
	}
	var body request.TaskBody
	if !bindBody(c, &body) {
		return
	}
	task, err := h.service.Update(c.Request.Context(), id, body.Input())
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Data(c, http.StatusOK, response.FromTask(task))
}

func (h *Task) Delete(c *gin.Context) {
	id, ok := bindID(c)
	if !ok {
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		h.handleError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func bindID(c *gin.Context) (int64, bool) {
	var params request.TaskID
	if err := c.ShouldBindUri(&params); err != nil {
		response.Error(c, http.StatusBadRequest, "INVALID_TASK_ID", "id must be a positive integer")
		return 0, false
	}
	return params.ID, true
}

func bindBody(c *gin.Context, body *request.TaskBody) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			response.Error(c, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE", "request body exceeds 1 MiB")
		} else {
			response.Error(c, http.StatusBadRequest, "INVALID_TASK_BODY", "send a JSON object with a title and an optional boolean completed")
		}
		return false
	}
	return true
}

func (h *Task) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domainerrors.ErrInvalidTitle):
		response.Error(c, http.StatusBadRequest, "INVALID_TASK_TITLE", err.Error())
	case errors.Is(err, domainerrors.ErrNotFound):
		response.Error(c, http.StatusNotFound, "TASK_NOT_FOUND", err.Error())
	default:
		h.log.Error("task request failed", "route", c.FullPath(), "error", err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}

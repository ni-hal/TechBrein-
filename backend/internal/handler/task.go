package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourorg/projectmgmt/internal/domain"
	"github.com/yourorg/projectmgmt/internal/service"
)

type TaskHandler struct{ svc *service.TaskService }

func NewTaskHandler(s *service.TaskService) *TaskHandler { return &TaskHandler{s} }

// CreateTask godoc
// @Summary      Create task
// @Tags         tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body body domain.CreateTaskRequest true "Task"
// @Success      201  {object} domain.Task
// @Router       /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	var req domain.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.svc.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

// AssignTask godoc
// @Summary      Assign task
// @Tags         tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path int                       true "Task ID"
// @Param        body body domain.AssignTaskRequest  true "Assignee"
// @Success      200  {object} domain.Task
// @Router       /tasks/{id}/assign [patch]
func (h *TaskHandler) Assign(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req domain.AssignTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.svc.Assign(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// UpdateTaskStatus godoc
// @Summary      Update task status
// @Tags         tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path int                             true "Task ID"
// @Param        body body domain.UpdateTaskStatusRequest  true "Status"
// @Success      200  {object} domain.Task
// @Router       /tasks/{id}/status [patch]
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req domain.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.svc.UpdateStatus(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

// ListTasks godoc
// @Summary      List tasks
// @Tags         tasks
// @Security     BearerAuth
// @Produce      json
// @Param        project_id   query int    false "Filter by project"
// @Param        status       query string false "Filter by status" Enums(todo,in_progress,done)
// @Param        assigned_to  query int    false "Filter by user"
// @Param        page         query int    false "Page"  default(1)
// @Param        limit        query int    false "Limit" default(10)
// @Success      200          {object} domain.PagedResponse
// @Router       /tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 { page = 1 }
	if limit < 1 || limit > 100 { limit = 10 }

	f := domain.TaskFilter{Page: page, Limit: limit}
	if v := c.Query("project_id"); v != "" {
		id, _ := strconv.Atoi(v)
		f.ProjectID = &id
	}
	if v := c.Query("status"); v != "" {
		s := domain.TaskStatus(v)
		f.Status = &s
	}
	if v := c.Query("assigned_to"); v != "" {
		id, _ := strconv.Atoi(v)
		f.AssignedTo = &id
	}

	tasks, total, err := h.svc.List(f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, domain.PagedResponse{
		Data:       tasks,
		Pagination: domain.Pagination{Page: page, Limit: limit, Total: total},
	})
}

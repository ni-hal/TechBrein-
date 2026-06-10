package service

import (
	"github.com/yourorg/projectmgmt/internal/domain"
	"github.com/yourorg/projectmgmt/internal/repository"
)

type TaskService struct{ repo *repository.TaskRepo }

func NewTaskService(r *repository.TaskRepo) *TaskService { return &TaskService{r} }

func (s *TaskService) Create(req domain.CreateTaskRequest) (*domain.Task, error) {
	t := &domain.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      domain.StatusTodo,
		ProjectID:   req.ProjectID,
		AssignedTo:  req.AssignedTo,
		DueDate:     req.DueDate,
	}
	return t, s.repo.Create(t)
}

func (s *TaskService) Assign(id int, req domain.AssignTaskRequest) (*domain.Task, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	t.AssignedTo = &req.AssignedTo
	return t, s.repo.Update(t)
}

func (s *TaskService) UpdateStatus(id int, req domain.UpdateTaskStatusRequest) (*domain.Task, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	t.Status = req.Status
	return t, s.repo.Update(t)
}

func (s *TaskService) List(f domain.TaskFilter) ([]domain.Task, int, error) {
	return s.repo.List(f)
}

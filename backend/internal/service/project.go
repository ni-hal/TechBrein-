package service

import (
	"github.com/yourorg/projectmgmt/internal/domain"
	"github.com/yourorg/projectmgmt/internal/repository"
)

type ProjectService struct{ repo *repository.ProjectRepo }

func NewProjectService(r *repository.ProjectRepo) *ProjectService { return &ProjectService{r} }

func (s *ProjectService) Create(req domain.CreateProjectRequest, userID int) (*domain.Project, error) {
	p := &domain.Project{Name: req.Name, Description: req.Description, CreatedBy: userID}
	return p, s.repo.Create(p)
}

func (s *ProjectService) List(page, limit int) ([]domain.Project, int, error) {
	return s.repo.List(page, limit)
}

func (s *ProjectService) Update(id int, req domain.UpdateProjectRequest) (*domain.Project, error) {
	p, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Description != "" {
		p.Description = req.Description
	}
	return p, s.repo.Update(p)
}

func (s *ProjectService) Delete(id int) error {
	return s.repo.Delete(id)
}

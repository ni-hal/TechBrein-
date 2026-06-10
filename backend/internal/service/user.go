package service

import (
	"golang.org/x/crypto/bcrypt"
	"github.com/yourorg/projectmgmt/internal/domain"
	"github.com/yourorg/projectmgmt/internal/repository"
)

type UserService struct{ repo *repository.UserRepo }

func NewUserService(r *repository.UserRepo) *UserService { return &UserService{r} }

func (s *UserService) Create(req domain.CreateUserRequest) (*domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u := &domain.User{Name: req.Name, Email: req.Email, Password: string(hash), Role: req.Role}
	return u, s.repo.Create(u)
}

func (s *UserService) List(page, limit int) ([]domain.User, int, error) {
	return s.repo.List(page, limit)
}

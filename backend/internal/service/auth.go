package service

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"github.com/yourorg/projectmgmt/internal/domain"
	"github.com/yourorg/projectmgmt/internal/repository"
	"github.com/yourorg/projectmgmt/pkg"
)

type AuthService struct{ userRepo *repository.UserRepo }

func NewAuthService(r *repository.UserRepo) *AuthService { return &AuthService{r} }

func (s *AuthService) Login(req domain.LoginRequest) (string, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}
	return pkg.GenerateToken(user.ID, user.Role)
}

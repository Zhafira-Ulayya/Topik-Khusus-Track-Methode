package services

import (
	"context"
	"fmt"

	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/repository"
)

// UserService defines business logic for users.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error)
	GetAllUsers(ctx context.Context) ([]models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	DeleteUser(ctx context.Context, id string) error
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService returns a new UserService.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	if errs := req.Validate(); errs != nil {
		return nil, fmt.Errorf("validation failed: %v", errs)
	}
	return s.repo.Create(ctx, req)
}

func (s *userService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *userService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	if id == "" {
		return nil, fmt.Errorf("user id is required")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *userService) DeleteUser(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("user id is required")
	}
	return s.repo.Delete(ctx, id)
}

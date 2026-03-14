package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/services"
)

// ── Mock Repository ──────────────────────────────────────────────

type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) Create(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserRepo) GetAll(ctx context.Context) ([]models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.User), args.Error(1)
}

func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserRepo) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ── Tests ────────────────────────────────────────────────────────

func TestCreateUser_Success(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	req := models.CreateUserRequest{Name: "Alice", Email: "alice@example.com"}
	expected := &models.User{
		ID:        "test-uuid",
		Name:      "Alice",
		Email:     "alice@example.com",
		CreatedAt: time.Now().UTC(),
	}

	repo.On("Create", mock.Anything, req).Return(expected, nil)

	user, err := svc.CreateUser(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, expected.Name, user.Name)
	assert.Equal(t, expected.Email, user.Email)
	repo.AssertExpectations(t)
}

func TestCreateUser_ValidationError(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	req := models.CreateUserRequest{Name: "", Email: ""}
	user, err := svc.CreateUser(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, user)
	repo.AssertNotCalled(t, "Create")
}

func TestGetAllUsers_Success(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	expected := []models.User{
		{ID: "1", Name: "Alice", Email: "alice@example.com", CreatedAt: time.Now().UTC()},
		{ID: "2", Name: "Bob", Email: "bob@example.com", CreatedAt: time.Now().UTC()},
	}

	repo.On("GetAll", mock.Anything).Return(expected, nil)

	users, err := svc.GetAllUsers(context.Background())
	assert.NoError(t, err)
	assert.Len(t, users, 2)
	repo.AssertExpectations(t)
}

func TestGetUserByID_NotFound(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	repo.On("GetByID", mock.Anything, "nonexistent").Return(nil, nil)

	user, err := svc.GetUserByID(context.Background(), "nonexistent")
	assert.NoError(t, err)
	assert.Nil(t, user)
	repo.AssertExpectations(t)
}

func TestGetUserByID_EmptyID(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	user, err := svc.GetUserByID(context.Background(), "")
	assert.Error(t, err)
	assert.Nil(t, user)
}

func TestDeleteUser_Success(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	repo.On("Delete", mock.Anything, "abc123").Return(nil)

	err := svc.DeleteUser(context.Background(), "abc123")
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestDeleteUser_RepoError(t *testing.T) {
	repo := new(mockUserRepo)
	svc := services.NewUserService(repo)

	repo.On("Delete", mock.Anything, "abc123").Return(fmt.Errorf("redis error"))

	err := svc.DeleteUser(context.Background(), "abc123")
	assert.Error(t, err)
	repo.AssertExpectations(t)
}

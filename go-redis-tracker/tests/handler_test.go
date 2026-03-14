package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/go-redis-tracker/internal/handlers"
	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/services"
)

// ── Mock Service ────────────────────────────────────────────────

type mockUserService struct {
	mock.Mock
}

func (m *mockUserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.User), args.Error(1)
}

func (m *mockUserService) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserService) DeleteUser(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ── Helper ──────────────────────────────────────────────────────

func setupUserHandler(svc services.UserService) *chi.Mux {
	h := handlers.NewUserHandler(svc)
	r := chi.NewRouter()
	r.Post("/users", h.Create)
	r.Get("/users", h.GetAll)
	r.Get("/users/{id}", h.GetByID)
	r.Delete("/users/{id}", h.Delete)
	return r
}

// ── Tests ───────────────────────────────────────────────────────

func TestCreateUserHandler_InvalidJSON(t *testing.T) {
	svc := new(mockUserService)
	router := setupUserHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader("not json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp models.APIResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.False(t, resp.Success)
}

func TestCreateUserHandler_ValidationFail(t *testing.T) {
	svc := new(mockUserService)
	router := setupUserHandler(svc)

	body := `{"name":"","email":""}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestGetAllUsersHandler_Success(t *testing.T) {
	svc := new(mockUserService)
	router := setupUserHandler(svc)

	expected := []models.User{
		{ID: "1", Name: "Alice", Email: "alice@example.com"},
	}

	svc.On("GetAllUsers", mock.Anything).Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp models.APIResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.True(t, resp.Success)
	svc.AssertExpectations(t)
}

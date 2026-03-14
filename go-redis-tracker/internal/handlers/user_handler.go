package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis-tracker/internal/models"
	"github.com/go-redis-tracker/internal/services"
)

// UserHandler handles HTTP requests for the user resource.
type UserHandler struct {
	service services.UserService
}

// NewUserHandler returns a new UserHandler.
func NewUserHandler(service services.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// Create handles POST /users.
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest,
			models.NewErrorResponse("invalid request body", nil))
		return
	}

	if errs := req.Validate(); errs != nil {
		writeJSON(w, http.StatusUnprocessableEntity,
			models.NewErrorResponse("validation failed", errs))
		return
	}

	user, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			models.NewErrorResponse("failed to create user", err.Error()))
		return
	}

	writeJSON(w, http.StatusCreated,
		models.NewSuccessResponse("user created", user))
}

// GetAll handles GET /users.
func (h *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetAllUsers(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			models.NewErrorResponse("failed to fetch users", err.Error()))
		return
	}

	writeJSON(w, http.StatusOK,
		models.NewSuccessResponse("users retrieved", users))
}

// GetByID handles GET /users/{id}.
func (h *UserHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest,
			models.NewErrorResponse("missing user id", nil))
		return
	}

	user, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError,
			models.NewErrorResponse("failed to fetch user", err.Error()))
		return
	}

	if user == nil {
		writeJSON(w, http.StatusNotFound,
			models.NewErrorResponse("user not found", nil))
		return
	}

	writeJSON(w, http.StatusOK,
		models.NewSuccessResponse("user retrieved", user))
}

// Delete handles DELETE /users/{id}.
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest,
			models.NewErrorResponse("missing user id", nil))
		return
	}

	if err := h.service.DeleteUser(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError,
			models.NewErrorResponse("failed to delete user", err.Error()))
		return
	}

	writeJSON(w, http.StatusOK,
		models.NewSuccessResponse("user deleted", nil))
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/redis/go-redis/v9"

	"github.com/go-redis-tracker/internal/handlers"
	"github.com/go-redis-tracker/internal/middleware"
	"github.com/go-redis-tracker/internal/repository"
	"github.com/go-redis-tracker/internal/services"
	"github.com/go-redis-tracker/internal/tracker"
)

// Setup creates the chi router with all middleware and routes wired up.
func Setup(redisClient *redis.Client) *chi.Mux {
	// ── Repositories ─────────────────────────────────────────────
	userRepo := repository.NewUserRepository(redisClient)
	trackingRepo := repository.NewTrackingRepository(redisClient)

	// ── Services ─────────────────────────────────────────────────
	userService := services.NewUserService(userRepo)

	// ── Tracker ──────────────────────────────────────────────────
	t := tracker.New(trackingRepo)

	// ── Handlers ─────────────────────────────────────────────────
	userHandler := handlers.NewUserHandler(userService)
	healthHandler := handlers.NewHealthHandler(redisClient, t)

	// ── Router ───────────────────────────────────────────────────
	r := chi.NewRouter()

	// Global middleware (order matters)
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Tracking(t))

	// Health
	r.Get("/health", healthHandler.Check)

	// Tracking viewer
	r.Get("/tracking", healthHandler.GetTracking)

	// Users
	r.Route("/users", func(r chi.Router) {
		r.Post("/", userHandler.Create)
		r.Get("/", userHandler.GetAll)
		r.Get("/{id}", userHandler.GetByID)
		r.Delete("/{id}", userHandler.Delete)
	})

	return r
}

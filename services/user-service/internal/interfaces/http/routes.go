package http

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/middleware"
)

// NewRouter creates a new HTTP router
func NewRouter(handlers *Handlers, jwtAuth *middleware.JWTAuth, log *logger.Logger) *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.CORS(
		[]string{"*"},
		[]string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		[]string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
	))

	// Health check
	r.Get("/health", handlers.Health)

	// API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes (no auth required)
		r.Group(func(r chi.Router) {
			r.Post("/auth/register", handlers.Register)
			r.Post("/auth/login", handlers.Login)
			r.Post("/auth/refresh", handlers.RefreshToken)
		})

		// Protected routes (auth required)
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.Authenticate)

			// Current user routes
			r.Get("/users/me", handlers.GetCurrentUser)
			r.Patch("/users/me", handlers.UpdateProfile)
			r.Post("/users/me/password", handlers.ChangePassword)
			r.Post("/users/me/addresses", handlers.AddAddress)
		})

		// Admin routes
		r.Group(func(r chi.Router) {
			r.Use(jwtAuth.Authenticate)
			r.Use(jwtAuth.RequireRoles("admin"))

			r.Get("/users", handlers.ListUsers)
			r.Get("/users/search", handlers.SearchUsers)
			r.Get("/users/{id}", handlers.GetUser)
		})
	})

	return r
}



package router

import (
	"log/slog"
	"net/http"

	"github.com/gharsallahmoez/multi-tenant-api/internal/domain"
	"github.com/gharsallahmoez/multi-tenant-api/internal/handler"
	"github.com/gharsallahmoez/multi-tenant-api/internal/middleware"
	"github.com/gharsallahmoez/multi-tenant-api/internal/service"
	"github.com/go-chi/chi/v5"
)

func New(
	authSvc *service.AuthService,
	projectSvc *service.ProjectService,
	tokenSvc domain.TokenService,
	log *slog.Logger,
) *chi.Mux {
	r := chi.NewRouter()

	// Logger middleware
	r.Use(middleware.RequestLogger(log))

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	projectHandler := handler.NewProjectHandler(projectSvc)

	// Health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// login
	r.Post("/auth/login", authHandler.Login)

	// tenant routes
	r.Route("/tenants/{tenantId}", func(r chi.Router) {
		r.Use(middleware.Authenticate(tokenSvc))
		r.Use(middleware.TenantGuard)

		r.With(middleware.RequireRole("admin", "viewer")).Get("/projects", projectHandler.List)
		r.With(middleware.RequireRole("admin", "viewer")).Get("/projects/{id}", projectHandler.Get)
		r.With(middleware.RequireRole("admin")).Post("/projects", projectHandler.Create)
		r.With(middleware.RequireRole("admin")).Delete("/projects/{id}", projectHandler.Delete)
	})

	return r
}

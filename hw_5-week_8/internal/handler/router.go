package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"hw5/internal/middleware"
)

func NewRouter(userService UserService) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.Recover)

	userHandler := NewUserHandler(userService)

	r.Get("/healthz", Healthz)

	r.Route("/users", func(r chi.Router) {
		r.Get("/", userHandler.List)
		r.Post("/", userHandler.Create)
		r.Get("/{user_id}", userHandler.GetByID)
		r.Put("/{user_id}", userHandler.Update)
		r.Delete("/{user_id}", userHandler.Delete)
	})

	return r
}

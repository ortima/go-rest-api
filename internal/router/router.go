package router

import (
	"net/http"

	"rest-api/internal/database"
	"rest-api/internal/handlers"
	"rest-api/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func NewRouter(taskStore *database.TaskStore) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logging)

	h := handlers.NewHandlers(taskStore)

	r.Route("/api", func(r chi.Router) {

		// public
		r.Get("/tasks", h.GetAllTasks)

		// protected
		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth)

			r.Post("/tasks", h.CreateTask)

			r.Route("/tasks/{id}", func(r chi.Router) {
				r.Get("/", h.GetTaskById)
				r.Put("/", h.UpdateTask)
				r.Delete("/", h.DeleteTask)
			})
		})
	})

	return r
}

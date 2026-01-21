package router

import (
	"net/http"
	"rest-api/internal/app"
	"rest-api/internal/auth"
	"rest-api/internal/handlers/tasks"
	"rest-api/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func NewRouter(a *app.App) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logging)

	taskHandler := tasks.NewHandlers(a.Stores.TaskStore)
	authHandler := auth.NewAuthHandler(a.Stores.UserStore, a.JWTSecret)

	r.Route("/api", func(r chi.Router) {

		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)

		// Tasks routes
		r.Route("/tasks", func(r chi.Router) {
			r.Get("/", taskHandler.GetAllTasks)

			r.Group(func(r chi.Router) {
				//r.Use(middleware.AuthMiddleware(a.JWTSecret))
				r.Post("/", taskHandler.CreateTask)

				r.Get("/{id}", taskHandler.GetTaskById)
				r.Put("/{id}", taskHandler.UpdateTask)
				r.Delete("/{id}", taskHandler.DeleteTask)

			})
		})

	})

	return r
}

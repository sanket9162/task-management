package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (app *application) routes() http.Handler {
	mux := chi.NewRouter()

	// Public Routes
	mux.Get("/", app.handler.Home)
	mux.Post("/register", app.handler.Register)
	mux.Post("/login", app.handler.Login)
	mux.Post("/refresh", app.handler.RefreshToken)
	mux.Get("/logout", app.handler.Logout)

	// Protected Routes
	mux.Group(func(r chi.Router) {
		r.Use(app.middleware.Auth)

		// Categories
		r.Post("/categories", app.handler.CreateCategory)
		r.Get("/categories", app.handler.GetCategories)
		r.Put("/categories/{id}", app.handler.UpdateCategory)
		r.Delete("/categories/{id}", app.handler.DeleteCategory)

		r.Post("/tasks", app.handler.CreateTask)
		r.Get("/tasks", app.handler.GetTasks)
		r.Get("/tasks/{id}", app.handler.GetTaskByID)
		r.Put("/tasks/{id}", app.handler.UpdateTask)
		r.Delete("/tasks/{id}", app.handler.DeleteTask)
	})

	return mux
}

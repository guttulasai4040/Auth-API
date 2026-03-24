package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"auth-system/handlers"
	"auth-system/middleware"
)

func SetupRoutes() http.Handler {

	r := chi.NewRouter()

	r.Post("/register", handlers.Register)
	r.Post("/login", handlers.Login)

	r.Group(func(r chi.Router) {

		r.Use(middleware.AuthMiddleware)

		r.Get("/profile", handlers.Profile)

	})

	return r
}

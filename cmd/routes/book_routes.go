package routes

import (
	"books/cmd/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// SetupRoutes configura todas las rutas
func SetupRoutes(bookHandler *handlers.BookHandler) *chi.Mux {
	r := chi.NewRouter()

	// Añadimos middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer) //

	// Ruta principal para manejar libros
	r.HandleFunc("/books/*", bookHandler.HandleBooks)

	return r
}

package main

import (
	"log"
	"net/http"

	"books/cmd/handlers"
	"books/cmd/repositories"
	"books/cmd/routes"
)

func main() {
	// 1. Inicializar el Repositorio (Base de Datos)
	dbPath := "./books.db" // Esto creará el archivo books.db
	bookRepo, err := repositories.NewSqliteBookRepository(dbPath)
	if err != nil {
		log.Fatalf("Error al inicializar el repositorio: %v", err)
	}

	// 2. Inicializar el Handler (pasándole el repositorio)
	bookHandler := handlers.NewBookHandler(bookRepo)

	// 3. Configurar las Rutas (y capturar el router 'r' que devuelve)
	r := routes.SetupRoutes(bookHandler) // <--- Esta línea es la que cambia

	// 4. Iniciar el Servidor (usando el router 'r')
	port := ":3030" // Usamos tu puerto 3030
	log.Printf("Servidor iniciando en http://localhost%s\n", port)
	if err := http.ListenAndServe(port, r); err != nil { // <--- Y esta
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

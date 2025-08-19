package main

import (
	"log"
	"net/http"
	file_routes "voice-and-data/file-server.com/file/infrastructure/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

	r := gin.Default()
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:4200"},
		AllowedMethods: []string{"POST", "GET", "PUT", "DELETE"},
		AllowedHeaders: []string{"Accept", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization"},
		AllowCredentials: true,
		Debug: true,
	})
	file_routes.FilesRoutes(r)

	handler := c.Handler(r)

	http.ListenAndServe(":9080", handler)
}
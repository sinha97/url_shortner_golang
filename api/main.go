package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
	"github.com/sinha97/url_shortner_golang/routes"
)

func setupRoutes(app *fiber.App) {
	app.Get("/:url", routes.ResolveURL)
	app.Post("/api/v1", routes.ShortenURL)
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file", err)
		panic("Error loading .env file")
	}
	// Initialize the database connection
	// db := database.New()

	// Set up the routes
	app := fiber.New()
	app.Use(logger.New()) // Limit to 10 requests per minute
	setupRoutes(app)

	// Start the server
	// log.Fatal(http.ListenAndServe(":8080", nil))
	log.Fatal(app.Listen(os.Getenv("APP_PORT")))
}

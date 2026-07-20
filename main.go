package main

import (
	"log"
	"os"

	"kiddostyle-backend/config"
	"kiddostyle-backend/routes"
	"kiddostyle-backend/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found. Reading environment variables directly.")
	}

	// 2. Connect to MongoDB Atlas
	config.ConnectDB()

	// 2.5 Initialize S3 client
	utils.InitS3()

	// 3. Initialize Fiber App
	app := fiber.New(fiber.Config{
		AppName: "Kiddostyle Premium API v1.0",
	})

	// 4. Middlewares
	app.Use(logger.New())  // Request logger
	app.Use(recover.New()) // Recover from panics

	// Setup CORS with dynamic origin matching for credentials
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return origin == "https://admin.kiddostyle.gcvdanta.com" ||
				origin == "https://kiddostyle.gcvdanta.com" ||
				origin == "http://localhost:3000" ||
				origin == "http://localhost:5173"
		},
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	// 5. Setup Routes
	routes.SetupRoutes(app)

	// 6. Listen and Serve
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server is starting on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}

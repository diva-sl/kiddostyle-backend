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

	// Setup CORS for both Local Development and Production
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, PATCH, OPTIONS",
		ExposeHeaders:    "Content-Length, Content-Type",
		AllowCredentials: false,
	}))

	// 5. Setup Routes
	routes.SetupRoutes(app)

	// 6. Listen and Serve
	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	log.Printf("Server is starting on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}

package main

import (
	"database/sql"
	"log"
	"os"
	"vibe-apps-backend/db"
	"vibe-apps-backend/internal/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// Get database URL from environment
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:password@db:5432/vibe_apps?sslmode=disable"
	}

	// Connect to database
	conn, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer conn.Close()

	// Test database connection
	if err := conn.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	// Create queries instance
	queries := db.New(conn)

	// Setup Gin router
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Create handlers
	appHandler := handlers.NewAppHandler(queries)
	authHandler := handlers.NewAuthHandler()

	// Public auth routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/logout", authHandler.Logout)
		auth.GET("/me", handlers.AuthMiddleware(), authHandler.Me)
	}

	// Protected app routes
	api := r.Group("/api")
	api.Use(handlers.AuthMiddleware()) // Apply auth middleware to all app routes
	{
		api.GET("/apps", appHandler.GetApps)
		api.GET("/apps/:id", appHandler.GetApp)
		api.POST("/apps", appHandler.CreateApp)
		api.PUT("/apps/:id", appHandler.UpdateApp)
		api.DELETE("/apps/:id", appHandler.DeleteApp)
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Get port from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}

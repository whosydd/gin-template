package router

import (
	"gin-template/internal/config"
	"gin-template/internal/handler"
	"gin-template/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Setup initializes and returns the Gin router
func Setup(cfg *config.Config) *gin.Engine {
	// Set gin mode
	gin.SetMode(cfg.Mode)

	// Create router
	r := gin.New()

	// Apply global middleware
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())

	// Initialize handlers
	helloHandler := handler.NewHelloHandler()
	healthHandler := handler.NewHealthHandler()

	// Health check routes
	r.GET("/health", healthHandler.Health)
	r.GET("/ready", healthHandler.Ready)

	// API routes
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Gin Template!",
			"version": "1.0.0",
		})
	})

	// Hello routes
	r.GET("/hello", helloHandler.Hello)
	r.GET("/hello/:name", helloHandler.HelloName)

	// API v1 group (example for versioning)
	v1 := r.Group("/api/v1")
	{
		v1.GET("/hello", helloHandler.Hello)
		v1.GET("/hello/:name", helloHandler.HelloName)
	}

	return r
}

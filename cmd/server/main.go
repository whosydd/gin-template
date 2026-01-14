package main

import (
	"log"

	"gin-template/internal/config"
	"gin-template/internal/router"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Setup router
	r := router.Setup(cfg)

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

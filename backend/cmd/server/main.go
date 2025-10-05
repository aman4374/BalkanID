package main

import (
    "log"
    "github.com/aman4374/filevault/internal/api/routes"
    "github.com/aman4374/filevault/internal/config"
    "github.com/aman4374/filevault/internal/database"
)

func main() {
    // Load configuration
    cfg := config.Load()
    
    // Initialize database
    db, err := database.Initialize(cfg.DatabaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()
    
    // Setup routes and start server
    router := routes.Setup(db)
    log.Printf("Server starting on port %s", cfg.Port)
    if err := router.Run(":" + cfg.Port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}
package routes

import (
    "database/sql"
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "github.com/aman4374/filevault/internal/api/handlers"
    "github.com/aman4374/filevault/internal/api/middleware"
    "github.com/aman4374/filevault/internal/config"
    "github.com/aman4374/filevault/internal/services"
)

func Setup(db *sql.DB) *gin.Engine {
    router := gin.Default()
    
    // Load config
    cfg := config.Load()
    
    // CORS
    router.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:3000"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))
    
    // Initialize services
    authService := services.NewAuthService(db, cfg.JWTSecret)
    fileService := services.NewFileService(db, cfg.StoragePath)
    folderService := services.NewFolderService(db)
    adminService := services.NewAdminService(db)
    
    // Initialize handlers
    authHandler := handlers.NewAuthHandler(authService)
    fileHandler := handlers.NewFileHandler(fileService)
    folderHandler := handlers.NewFolderHandler(folderService)
    adminHandler := handlers.NewAdminHandler(adminService)
    
    // Cleanup rate limits periodically
    middleware.CleanupRateLimits(db)
    
    // Public routes
    api := router.Group("/api/v1")
    {
        api.POST("/auth/register", authHandler.Register)
        api.POST("/auth/login", authHandler.Login)
        api.GET("/files/download/:id", fileHandler.DownloadFile)
    }
    
    // Protected routes
    protected := api.Group("/")
    protected.Use(middleware.AuthMiddleware(cfg.JWTSecret, authService))
    protected.Use(middleware.RateLimitMiddleware(db, cfg.RateLimit))
    {
        // User routes
        protected.GET("/auth/profile", authHandler.GetProfile)
        
        // File routes
        protected.POST("/files/upload", fileHandler.UploadFile)
        protected.GET("/files", fileHandler.ListFiles)
        protected.DELETE("/files/:id", fileHandler.DeleteFile)
        protected.PUT("/files/:id/share", fileHandler.ShareFile)
        protected.GET("/files/stats", fileHandler.GetStorageStats)
        
        // Folder routes
        protected.POST("/folders", folderHandler.CreateFolder)
        protected.GET("/folders", folderHandler.ListFolders)
        protected.PUT("/folders/:id", folderHandler.UpdateFolder)
        protected.DELETE("/folders/:id", folderHandler.DeleteFolder)
        protected.PUT("/folders/:id/move", folderHandler.MoveToFolder)
    }
    
    // Admin routes
    admin := api.Group("/admin")
    admin.Use(middleware.AuthMiddleware(cfg.JWTSecret, authService))
    admin.Use(middleware.AdminMiddleware())
    {
        admin.GET("/files", adminHandler.ListAllFiles)
        admin.GET("/users", adminHandler.ListUsers)
        admin.GET("/stats", adminHandler.GetSystemStats)
        admin.GET("/audit-logs", adminHandler.GetAuditLogs)
    }
    
    // Health check
    router.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "healthy"})
    })
    
    return router
}
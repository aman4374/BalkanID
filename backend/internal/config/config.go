package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    Port         string
    DatabaseURL  string
    StoragePath  string
    JWTSecret    string
    MaxFileSize  int64
    RateLimit    int
    StorageQuota int64
}

func Load() *Config {
    godotenv.Load()
    
    return &Config{
        Port:         getEnv("PORT", "8080"),
        DatabaseURL:  getEnv("DATABASE_URL", "postgresql://user:password@localhost/filevault?sslmode=disable"),
        StoragePath:  getEnv("STORAGE_PATH", "./storage/files"),
        JWTSecret:    getEnv("JWT_SECRET", "your-secret-key"),
        MaxFileSize:  10 * 1024 * 1024, // 10MB default
        RateLimit:    2,                 // 2 requests per second
        StorageQuota: 10 * 1024 * 1024, // 10MB default
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
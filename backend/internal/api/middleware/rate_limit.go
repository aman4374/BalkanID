package middleware

import (
    "database/sql"
    "fmt"
    "net/http"
    "time"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func RateLimitMiddleware(db *sql.DB, requestsPerSecond int) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID, exists := c.Get("user_id")
        if !exists {
            c.Next()
            return
        }
        
        uid := userID.(uuid.UUID)
        endpoint := c.Request.URL.Path
        now := time.Now()
        windowStart := now.Truncate(time.Second)
        
        var count int
        err := db.QueryRow(`
            SELECT requests FROM rate_limits
            WHERE user_id = $1 AND endpoint = $2 AND window_start = $3`,
            uid, endpoint, windowStart,
        ).Scan(&count)
        
        if err == sql.ErrNoRows {
            // First request in this window
            _, err = db.Exec(`
                INSERT INTO rate_limits (user_id, endpoint, requests, window_start)
                VALUES ($1, $2, 1, $3)`,
                uid, endpoint, windowStart,
            )
            c.Next()
            return
        }
        
        if count >= requestsPerSecond {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": fmt.Sprintf("Rate limit exceeded. Max %d requests per second", requestsPerSecond),
            })
            c.Abort()
            return
        }
        
        // Increment counter
        db.Exec(`
            UPDATE rate_limits 
            SET requests = requests + 1
            WHERE user_id = $1 AND endpoint = $2 AND window_start = $3`,
            uid, endpoint, windowStart,
        )
        
        c.Next()
    }
}

func CleanupRateLimits(db *sql.DB) {
    // Run this periodically to clean old rate limit entries
    ticker := time.NewTicker(1 * time.Hour)
    go func() {
        for range ticker.C {
            db.Exec("DELETE FROM rate_limits WHERE window_start < $1",
                time.Now().Add(-1*time.Hour))
        }
    }()
}
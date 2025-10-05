package middleware

import (
    "bytes"
    "database/sql"
    "encoding/json"
    "io"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
)

// AuditMiddleware logs API requests for audit purposes
func AuditMiddleware(db *sql.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Skip audit for certain endpoints
        skipPaths := []string{"/health", "/api/v1/auth/login", "/api/v1/auth/register"}
        for _, path := range skipPaths {
            if c.Request.URL.Path == path {
                c.Next()
                return
            }
        }
        
        // Get user ID if authenticated
        var userID *uuid.UUID
        if id, exists := c.Get("user_id"); exists {
            uid := id.(uuid.UUID)
            userID = &uid
        }
        
        // Capture request body for POST/PUT requests
        var requestBody map[string]interface{}
        if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
            bodyBytes, _ := io.ReadAll(c.Request.Body)
            c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
            json.Unmarshal(bodyBytes, &requestBody)
        }
        
        // Process request
        c.Next()
        
        // Log audit after request is processed
        if userID != nil {
            action := c.Request.Method + " " + c.Request.URL.Path
            details := models.JSONB{
                "method":      c.Request.Method,
                "path":        c.Request.URL.Path,
                "query":       c.Request.URL.Query(),
                "status_code": c.Writer.Status(),
            }
            
            if len(requestBody) > 0 {
                // Remove sensitive data
                delete(requestBody, "password")
                delete(requestBody, "password_hash")
                details["request_body"] = requestBody
            }
            
            // Insert audit log (non-blocking)
            go func() {
                db.Exec(`
                    INSERT INTO audit_logs (user_id, action, ip_address, user_agent, details)
                    VALUES ($1, $2, $3, $4, $5)
                `, *userID, action, c.ClientIP(), c.Request.UserAgent(), details)
            }()
        }
    }
}

// LogAction is a helper function to log specific actions
func LogAction(db *sql.DB, userID uuid.UUID, action, resourceType string, resourceID *uuid.UUID, details map[string]interface{}) error {
    detailsJSON := models.JSONB(details)
    
    _, err := db.Exec(`
        INSERT INTO audit_logs (user_id, action, resource_type, resource_id, details)
        VALUES ($1, $2, $3, $4, $5)
    `, userID, action, resourceType, resourceID, detailsJSON)
    
    return err
}
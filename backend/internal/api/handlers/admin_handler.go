package handlers

import (
    "net/http"
    "strconv"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/services"
)

type AdminHandler struct {
    adminService *services.AdminService
}

func NewAdminHandler(adminService *services.AdminService) *AdminHandler {
    return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) ListAllFiles(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
    
    if page < 1 {
        page = 1
    }
    if pageSize < 1 || pageSize > 100 {
        pageSize = 20
    }
    
    offset := (page - 1) * pageSize
    
    files, total, err := h.adminService.GetAllFiles(pageSize, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "files":       files,
        "total":       total,
        "page":        page,
        "page_size":   pageSize,
        "total_pages": (total + pageSize - 1) / pageSize,
    })
}

func (h *AdminHandler) ListUsers(c *gin.Context) {
    users, err := h.adminService.GetAllUsers()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *AdminHandler) GetSystemStats(c *gin.Context) {
    stats, err := h.adminService.GetSystemStats()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, stats)
}

func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
    action := c.Query("action")
    userIDStr := c.Query("user_id")
    
    if page < 1 {
        page = 1
    }
    if pageSize < 1 || pageSize > 100 {
        pageSize = 50
    }
    
    offset := (page - 1) * pageSize
    
    var userID *uuid.UUID
    if userIDStr != "" {
        id, err := uuid.Parse(userIDStr)
        if err == nil {
            userID = &id
        }
    }
    
    logs, total, err := h.adminService.GetAuditLogs(userID, action, pageSize, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "logs":        logs,
        "total":       total,
        "page":        page,
        "page_size":   pageSize,
        "total_pages": (total + pageSize - 1) / pageSize,
    })
}

func (h *AdminHandler) ShareFiles(c *gin.Context) {
    adminID := c.MustGet("user_id").(uuid.UUID)
    
    var req struct {
        FileID  string   `json:"file_id" binding:"required"`
        UserIDs []string `json:"user_ids" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    fileID, err := uuid.Parse(req.FileID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
        return
    }
    
    var userIDs []uuid.UUID
    for _, idStr := range req.UserIDs {
        id, err := uuid.Parse(idStr)
        if err != nil {
            continue
        }
        userIDs = append(userIDs, id)
    }
    
    if len(userIDs) == 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "No valid user IDs provided"})
        return
    }
    
    err = h.adminService.ShareFileWithUsers(fileID, userIDs, adminID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Files shared successfully"})
}
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
    "github.com/aman4374/filevault/internal/services"
)

type FolderHandler struct {
    folderService *services.FolderService
}

func NewFolderHandler(folderService *services.FolderService) *FolderHandler {
    return &FolderHandler{folderService: folderService}
}

func (h *FolderHandler) CreateFolder(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    var req models.FolderCreate
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    folder, err := h.folderService.CreateFolder(userID, req.Name, req.ParentID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{"folder": folder})
}

func (h *FolderHandler) ListFolders(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    folders, err := h.folderService.ListFolders(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"folders": folders})
}

func (h *FolderHandler) UpdateFolder(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    folderID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid folder ID"})
        return
    }
    
    var req models.FolderUpdate
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    err = h.folderService.UpdateFolder(userID, folderID, &req)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Folder updated successfully"})
}

func (h *FolderHandler) DeleteFolder(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    folderID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid folder ID"})
        return
    }
    
    err = h.folderService.DeleteFolder(userID, folderID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Folder deleted successfully"})
}

func (h *FolderHandler) MoveToFolder(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    var req models.FolderMove
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    err := h.folderService.MoveFilesToFolder(userID, req.FileIDs, req.FolderID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "Files moved successfully"})
}
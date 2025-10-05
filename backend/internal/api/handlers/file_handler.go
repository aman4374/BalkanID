package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
    "github.com/aman4374/filevault/internal/services"
)

type FileHandler struct {
    fileService *services.FileService
}

func NewFileHandler(fileService *services.FileService) *FileHandler {
    return &FileHandler{fileService: fileService}
}

func (h *FileHandler) UploadFile(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    form, err := c.MultipartForm()
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data"})
        return
    }
    
    files := form.File["files"]
    if len(files) == 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "No files provided"})
        return
    }
    
    var uploadedFiles []*models.UserFile
    var errors []string
    
    for _, file := range files {
        userFile, err := h.fileService.UploadFile(userID, file)
        if err != nil {
            errors = append(errors, file.Filename+": "+err.Error())
            continue
        }
        uploadedFiles = append(uploadedFiles, userFile)
    }
    
    c.JSON(http.StatusOK, gin.H{
        "uploaded": uploadedFiles,
        "errors":   errors,
    })
}

func (h *FileHandler) ListFiles(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    search := c.Query("search")
    filters := make(map[string]interface{})
    
    if mimeType := c.Query("mime_type"); mimeType != "" {
        filters["mime_type"] = mimeType
    }
    
    files, err := h.fileService.ListUserFiles(userID, search, filters)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"files": files})
}

func (h *FileHandler) DeleteFile(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
        return
    }
    
    err = h.fileService.DeleteFile(userID, fileID)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

func (h *FileHandler) DownloadFile(c *gin.Context) {
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
        return
    }
    
    var userID *uuid.UUID
    if user, exists := c.Get("user_id"); exists {
        id := user.(uuid.UUID)
        userID = &id
    }
    
    _, filename, reader, err := h.fileService.DownloadFile(fileID, userID)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    defer reader.Close()
    
    c.Header("Content-Disposition", "attachment; filename="+filename)
    c.DataFromReader(http.StatusOK, -1, "application/octet-stream", reader, nil)
}

func (h *FileHandler) ShareFile(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    fileID, err := uuid.Parse(c.Param("id"))
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file ID"})
        return
    }
    
    var req struct {
        IsPublic    bool       `json:"is_public"`
        SharedWith  []string   `json:"shared_with"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    var sharedWithUUIDs []uuid.UUID
    for _, id := range req.SharedWith {
        uid, err := uuid.Parse(id)
        if err != nil {
            continue
        }
        sharedWithUUIDs = append(sharedWithUUIDs, uid)
    }
    
    err = h.fileService.ShareFile(userID, fileID, req.IsPublic, sharedWithUUIDs)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "File sharing updated"})
}

func (h *FileHandler) GetStorageStats(c *gin.Context) {
    userID := c.MustGet("user_id").(uuid.UUID)
    
    stats, err := h.fileService.GetStorageStats(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, stats)
}
package services

import (
    "database/sql"
    "errors"
    "fmt"
    "io"
    "mime/multipart"
    "os"
    "path/filepath"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
    "github.com/aman4374/filevault/internal/utils"
)

type FileService struct {
    db          *sql.DB
    storagePath string
}

func NewFileService(db *sql.DB, storagePath string) *FileService {
    // Create storage directory if it doesn't exist
    os.MkdirAll(storagePath, 0755)
    return &FileService{db: db, storagePath: storagePath}
}

func (s *FileService) UploadFile(userID uuid.UUID, fileHeader *multipart.FileHeader) (*models.UserFile, error) {
    file, err := fileHeader.Open()
    if err != nil {
        return nil, err
    }
    defer file.Close()
    
    // Check user storage quota
    var storageUsed, storageQuota int64
    err = s.db.QueryRow("SELECT storage_used, storage_quota FROM users WHERE id = $1", userID).
        Scan(&storageUsed, &storageQuota)
    if err != nil {
        return nil, err
    }
    
    if storageUsed+fileHeader.Size > storageQuota {
        return nil, errors.New("storage quota exceeded")
    }
    
    // Calculate file hash
    file.Seek(0, 0)
    hash, err := utils.CalculateFileHash(file)
    if err != nil {
        return nil, err
    }
    
    // Check if file already exists
    var existingFileID uuid.UUID
    var referenceCount int
    err = s.db.QueryRow("SELECT id, reference_count FROM files WHERE file_hash = $1", hash).
        Scan(&existingFileID, &referenceCount)
    
    tx, err := s.db.Begin()
    if err != nil {
        return nil, err
    }
    defer tx.Rollback()
    
    var fileID uuid.UUID
    var savedSize int64
    
    if err == sql.ErrNoRows {
        // New file, save to disk
        fileID = uuid.New()
        storageFileName := fmt.Sprintf("%s_%s", fileID.String(), fileHeader.Filename)
        storagePath := filepath.Join(s.storagePath, storageFileName)
        
        out, err := os.Create(storagePath)
        if err != nil {
            return nil, err
        }
        defer out.Close()
        
        file.Seek(0, 0)
        written, err := io.Copy(out, file)
        if err != nil {
            os.Remove(storagePath)
            return nil, err
        }
        
        // Validate MIME type
        mimeType := fileHeader.Header.Get("Content-Type")
        if mimeType == "" {
            mimeType = "application/octet-stream"
        }
        
        // Insert new file record
        err = tx.QueryRow(`
            INSERT INTO files (filename, original_name, file_hash, file_size, mime_type, storage_path)
            VALUES ($1, $2, $3, $4, $5, $6)
            RETURNING id`,
            storageFileName, fileHeader.Filename, hash, written, mimeType, storagePath,
        ).Scan(&fileID)
        
        if err != nil {
            os.Remove(storagePath)
            return nil, err
        }
        
        savedSize = written
    } else {
        // File exists, increment reference count
        fileID = existingFileID
        _, err = tx.Exec("UPDATE files SET reference_count = reference_count + 1 WHERE id = $1", fileID)
        if err != nil {
            return nil, err
        }
        savedSize = 0 // No additional storage used due to deduplication
    }
    
    // Create user-file relationship
    userFile := &models.UserFile{}
    err = tx.QueryRow(`
        INSERT INTO user_files (user_id, file_id, is_owner, is_public)
        VALUES ($1, $2, $3, $4)
        RETURNING id, user_id, file_id, is_owner, is_public, download_count, uploaded_at`,
        userID, fileID, true, false,
    ).Scan(&userFile.ID, &userFile.UserID, &userFile.FileID, 
        &userFile.IsOwner, &userFile.IsPublic, &userFile.DownloadCount, &userFile.UploadedAt)
    
    if err != nil {
        return nil, err
    }
    
    // Update user storage
    _, err = tx.Exec("UPDATE users SET storage_used = storage_used + $1 WHERE id = $2", 
        savedSize, userID)
    if err != nil {
        return nil, err
    }
    
    // Log audit
    _, err = tx.Exec(`
        INSERT INTO audit_logs (user_id, action, resource_type, resource_id)
        VALUES ($1, 'file_upload', 'file', $2)`,
        userID, fileID,
    )
    if err != nil {
        return nil, err
    }
    
    if err = tx.Commit(); err != nil {
        return nil, err
    }
    
    // Get complete file info
    s.db.QueryRow("SELECT * FROM files WHERE id = $1", fileID).Scan(
        &userFile.File.ID, &userFile.File.Filename, &userFile.File.OriginalName,
        &userFile.File.FileHash, &userFile.File.FileSize, &userFile.File.MimeType,
        &userFile.File.StoragePath, &userFile.File.ReferenceCount, &userFile.File.CreatedAt,
    )
    
    return userFile, nil
}

func (s *FileService) ListUserFiles(userID uuid.UUID, search string, filters map[string]interface{}) ([]*models.UserFile, error) {
    query := `
        SELECT uf.*, f.*, u.username
        FROM user_files uf
        JOIN files f ON uf.file_id = f.id
        JOIN users u ON uf.user_id = u.id
        WHERE uf.user_id = $1`
    
    args := []interface{}{userID}
    argCount := 1
    
    if search != "" {
        argCount++
        query += fmt.Sprintf(" AND f.original_name ILIKE $%d", argCount)
        args = append(args, "%"+search+"%")
    }
    
    // Add filters (mime_type, size_range, date_range, tags)
    if mimeType, ok := filters["mime_type"].(string); ok && mimeType != "" {
        argCount++
        query += fmt.Sprintf(" AND f.mime_type = $%d", argCount)
        args = append(args, mimeType)
    }
    
    query += " ORDER BY uf.uploaded_at DESC"
    
    rows, err := s.db.Query(query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var files []*models.UserFile
    for rows.Next() {
        uf := &models.UserFile{File: &models.File{}, Uploader: &models.User{}}
        err := rows.Scan(
            &uf.ID, &uf.UserID, &uf.FileID, &uf.FolderID, &uf.IsOwner,
            &uf.IsPublic, &uf.DownloadCount, &uf.Tags, &uf.UploadedAt,
            &uf.File.ID, &uf.File.Filename, &uf.File.OriginalName,
            &uf.File.FileHash, &uf.File.FileSize, &uf.File.MimeType,
            &uf.File.StoragePath, &uf.File.ReferenceCount, &uf.File.CreatedAt,
            &uf.Uploader.Username,
        )
        if err != nil {
            continue
        }
        files = append(files, uf)
    }
    
    return files, nil
}

func (s *FileService) DeleteFile(userID, fileID uuid.UUID) error {
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Check ownership
    var isOwner bool
    err = tx.QueryRow("SELECT is_owner FROM user_files WHERE user_id = $1 AND file_id = $2", 
        userID, fileID).Scan(&isOwner)
    if err != nil {
        return errors.New("file not found")
    }
    if !isOwner {
        return errors.New("only file owner can delete")
    }
    
    // Get file info
    var fileSize int64
    var referenceCount int
    var storagePath string
    err = tx.QueryRow("SELECT file_size, reference_count, storage_path FROM files WHERE id = $1", 
        fileID).Scan(&fileSize, &referenceCount, &storagePath)
    if err != nil {
        return err
    }
    
    // Delete user-file relationship
    _, err = tx.Exec("DELETE FROM user_files WHERE user_id = $1 AND file_id = $2", userID, fileID)
    if err != nil {
        return err
    }
    
    if referenceCount > 1 {
        // Decrement reference count
        _, err = tx.Exec("UPDATE files SET reference_count = reference_count - 1 WHERE id = $1", fileID)
    } else {
        // Delete file record and physical file
        _, err = tx.Exec("DELETE FROM files WHERE id = $1", fileID)
        if err == nil {
            os.Remove(storagePath)
        }
    }
    
    // Update user storage
    _, err = tx.Exec("UPDATE users SET storage_used = storage_used - $1 WHERE id = $2", 
        fileSize, userID)
    if err != nil {
        return err
    }
    
    // Log audit
    _, err = tx.Exec(`
        INSERT INTO audit_logs (user_id, action, resource_type, resource_id)
        VALUES ($1, 'file_delete', 'file', $2)`,
        userID, fileID,
    )
    
    return tx.Commit()
}

func (s *FileService) DownloadFile(fileID uuid.UUID, userID *uuid.UUID) (string, string, io.ReadCloser, error) {
    // Check access rights
    query := `
        SELECT f.storage_path, f.original_name, uf.is_public, uf.user_id
        FROM files f
        JOIN user_files uf ON f.id = uf.file_id
        WHERE f.id = $1`
    
    var storagePath, originalName string
    var isPublic bool
    var ownerID uuid.UUID
    
    err := s.db.QueryRow(query, fileID).Scan(&storagePath, &originalName, &isPublic, &ownerID)
    if err != nil {
        return "", "", nil, errors.New("file not found")
    }
    
    // Check access
    if !isPublic && (userID == nil || *userID != ownerID) {
        // Check if shared with user
        if userID != nil {
            var hasAccess bool
            s.db.QueryRow(`
                SELECT EXISTS(
                    SELECT 1 FROM shared_access 
                    WHERE resource_id = $1 AND resource_type = 'file' 
                    AND (shared_with = $2 OR shared_with IS NULL)
                )`, fileID, *userID).Scan(&hasAccess)
            
            if !hasAccess {
                return "", "", nil, errors.New("access denied")
            }
        } else {
            return "", "", nil, errors.New("access denied")
        }
    }
    
    // Increment download count
    s.db.Exec("UPDATE user_files SET download_count = download_count + 1 WHERE file_id = $1", fileID)
    
    // Log audit
    if userID != nil {
        s.db.Exec(`
            INSERT INTO audit_logs (user_id, action, resource_type, resource_id)
            VALUES ($1, 'file_download', 'file', $2)`,
            *userID, fileID,
        )
    }
    
    file, err := os.Open(storagePath)
    if err != nil {
        return "", "", nil, err
    }
    
    return storagePath, originalName, file, nil
}

func (s *FileService) ShareFile(userID, fileID uuid.UUID, isPublic bool, sharedWith []uuid.UUID) error {
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    // Update public status
    _, err = tx.Exec("UPDATE user_files SET is_public = $1 WHERE user_id = $2 AND file_id = $3", 
        isPublic, userID, fileID)
    if err != nil {
        return err
    }
    
    // Add shared access records
    for _, targetUserID := range sharedWith {
        _, err = tx.Exec(`
            INSERT INTO shared_access (resource_id, resource_type, shared_by, shared_with)
            VALUES ($1, 'file', $2, $3)
            ON CONFLICT DO NOTHING`,
            fileID, userID, targetUserID,
        )
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}

func (s *FileService) GetStorageStats(userID uuid.UUID) (map[string]interface{}, error) {
    var storageUsed, storageQuota int64
    err := s.db.QueryRow("SELECT storage_used, storage_quota FROM users WHERE id = $1", userID).
        Scan(&storageUsed, &storageQuota)
    if err != nil {
        return nil, err
    }
    
    // Calculate original size (without deduplication)
    var originalSize sql.NullInt64
    err = s.db.QueryRow(`
        SELECT SUM(f.file_size) 
        FROM user_files uf
        JOIN files f ON uf.file_id = f.id
        WHERE uf.user_id = $1`,
        userID,
    ).Scan(&originalSize)
    
    originalSizeValue := int64(0)
    if originalSize.Valid {
        originalSizeValue = originalSize.Int64
    }
    
    savings := originalSizeValue - storageUsed
    savingsPercentage := float64(0)
    if originalSizeValue > 0 {
        savingsPercentage = (float64(savings) / float64(originalSizeValue)) * 100
    }
    
    return map[string]interface{}{
        "storage_used":       storageUsed,
        "storage_quota":      storageQuota,
        "original_size":      originalSizeValue,
        "savings_bytes":      savings,
        "savings_percentage": savingsPercentage,
        "usage_percentage":   (float64(storageUsed) / float64(storageQuota)) * 100,
    }, nil
}
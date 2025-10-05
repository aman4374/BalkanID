package services

import (
    "database/sql"
    "fmt"
    "time"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
)

type AdminService struct {
    db *sql.DB
}

func NewAdminService(db *sql.DB) *AdminService {
    return &AdminService{db: db}
}

// GetAllFiles returns all files in the system with uploader details
func (s *AdminService) GetAllFiles(limit, offset int) ([]*models.UserFile, int, error) {
    // Get total count
    var totalCount int
    err := s.db.QueryRow("SELECT COUNT(*) FROM user_files").Scan(&totalCount)
    if err != nil {
        return nil, 0, err
    }
    
    query := `
        SELECT 
            uf.id, uf.user_id, uf.file_id, uf.folder_id, uf.is_owner,
            uf.is_public, uf.download_count, uf.tags, uf.uploaded_at,
            f.id, f.filename, f.original_name, f.file_hash, f.file_size,
            f.mime_type, f.storage_path, f.reference_count, f.created_at,
            u.username, u.email
        FROM user_files uf
        JOIN files f ON uf.file_id = f.id
        JOIN users u ON uf.user_id = u.id
        ORDER BY uf.uploaded_at DESC
        LIMIT $1 OFFSET $2
    `
    
    rows, err := s.db.Query(query, limit, offset)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    var files []*models.UserFile
    for rows.Next() {
        uf := &models.UserFile{
            File: &models.File{},
            Uploader: &models.User{},
        }
        
        err := rows.Scan(
            &uf.ID, &uf.UserID, &uf.FileID, &uf.FolderID, &uf.IsOwner,
            &uf.IsPublic, &uf.DownloadCount, &uf.Tags, &uf.UploadedAt,
            &uf.File.ID, &uf.File.Filename, &uf.File.OriginalName,
            &uf.File.FileHash, &uf.File.FileSize, &uf.File.MimeType,
            &uf.File.StoragePath, &uf.File.ReferenceCount, &uf.File.CreatedAt,
            &uf.Uploader.Username, &uf.Uploader.Email,
        )
        if err != nil {
            continue
        }
        
        files = append(files, uf)
    }
    
    return files, totalCount, nil
}

// GetAllUsers returns all users with their storage usage
func (s *AdminService) GetAllUsers() ([]*models.User, error) {
    query := `
        SELECT id, email, username, is_admin, storage_used, storage_quota, created_at, updated_at
        FROM users
        ORDER BY created_at DESC
    `
    
    rows, err := s.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var users []*models.User
    for rows.Next() {
        user := &models.User{}
        err := rows.Scan(
            &user.ID, &user.Email, &user.Username, &user.IsAdmin,
            &user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt,
        )
        if err != nil {
            continue
        }
        users = append(users, user)
    }
    
    return users, nil
}

// GetSystemStats returns system-wide statistics
func (s *AdminService) GetSystemStats() (map[string]interface{}, error) {
    stats := make(map[string]interface{})
    
    // Total users
    var totalUsers int
    err := s.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
    if err != nil {
        return nil, err
    }
    stats["total_users"] = totalUsers
    
    // Total files
    var totalFiles int
    err = s.db.QueryRow("SELECT COUNT(*) FROM files").Scan(&totalFiles)
    if err != nil {
        return nil, err
    }
    stats["total_files"] = totalFiles
    
    // Total storage used (actual)
    var totalStorageUsed sql.NullInt64
    err = s.db.QueryRow("SELECT SUM(storage_used) FROM users").Scan(&totalStorageUsed)
    if err != nil {
        return nil, err
    }
    if totalStorageUsed.Valid {
        stats["total_storage_used"] = totalStorageUsed.Int64
    } else {
        stats["total_storage_used"] = 0
    }
    
    // Total original size (without deduplication)
    var totalOriginalSize sql.NullInt64
    err = s.db.QueryRow(`
        SELECT SUM(f.file_size) 
        FROM user_files uf
        JOIN files f ON uf.file_id = f.id
    `).Scan(&totalOriginalSize)
    if err != nil {
        return nil, err
    }
    if totalOriginalSize.Valid {
        stats["total_original_size"] = totalOriginalSize.Int64
    } else {
        stats["total_original_size"] = 0
    }
    
    // Calculate savings
    originalSize := int64(0)
    storageUsed := int64(0)
    
    if totalOriginalSize.Valid {
        originalSize = totalOriginalSize.Int64
    }
    if totalStorageUsed.Valid {
        storageUsed = totalStorageUsed.Int64
    }
    
    savings := originalSize - storageUsed
    stats["deduplication_savings"] = savings
    
    if originalSize > 0 {
        stats["deduplication_percentage"] = (float64(savings) / float64(originalSize)) * 100
    } else {
        stats["deduplication_percentage"] = 0
    }
    
    // Total downloads
    var totalDownloads sql.NullInt64
    err = s.db.QueryRow("SELECT SUM(download_count) FROM user_files").Scan(&totalDownloads)
    if err != nil {
        return nil, err
    }
    if totalDownloads.Valid {
        stats["total_downloads"] = totalDownloads.Int64
    } else {
        stats["total_downloads"] = 0
    }
    
    // Files by type
    typeQuery := `
        SELECT mime_type, COUNT(*) as count
        FROM files
        GROUP BY mime_type
        ORDER BY count DESC
        LIMIT 10
    `
    rows, err := s.db.Query(typeQuery)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    fileTypes := make([]map[string]interface{}, 0)
    for rows.Next() {
        var mimeType string
        var count int
        if err := rows.Scan(&mimeType, &count); err == nil {
            fileTypes = append(fileTypes, map[string]interface{}{
                "type":  mimeType,
                "count": count,
            })
        }
    }
    stats["file_types"] = fileTypes
    
    // Recent activity (last 24 hours)
    yesterday := time.Now().Add(-24 * time.Hour)
    
    var recentUploads int
    err = s.db.QueryRow(`
        SELECT COUNT(*) FROM user_files 
        WHERE uploaded_at > $1
    `, yesterday).Scan(&recentUploads)
    if err != nil {
        recentUploads = 0
    }
    stats["recent_uploads_24h"] = recentUploads
    
    var recentUsers int
    err = s.db.QueryRow(`
        SELECT COUNT(*) FROM users 
        WHERE created_at > $1
    `, yesterday).Scan(&recentUsers)
    if err != nil {
        recentUsers = 0
    }
    stats["new_users_24h"] = recentUsers
    
    return stats, nil
}

// GetAuditLogs returns audit logs with pagination
func (s *AdminService) GetAuditLogs(userID *uuid.UUID, action string, limit, offset int) ([]*models.AuditLog, int, error) {
    // Build query based on filters
    countQuery := "SELECT COUNT(*) FROM audit_logs WHERE 1=1"
    dataQuery := `
        SELECT 
            al.id, al.user_id, al.action, al.resource_type, al.resource_id,
            al.details, al.ip_address, al.user_agent, al.created_at,
            u.username, u.email
        FROM audit_logs al
        JOIN users u ON al.user_id = u.id
        WHERE 1=1
    `
    
    args := []interface{}{}
    argCount := 0
    
    if userID != nil {
        argCount++
        countQuery += fmt.Sprintf(" AND user_id = $%d", argCount)
        dataQuery += fmt.Sprintf(" AND al.user_id = $%d", argCount)
        args = append(args, *userID)
    }
    
    if action != "" {
        argCount++
        countQuery += fmt.Sprintf(" AND action = $%d", argCount)
        dataQuery += fmt.Sprintf(" AND al.action = $%d", argCount)
        args = append(args, action)
    }
    
    // Get total count
    var totalCount int
    countArgs := make([]interface{}, len(args))
    copy(countArgs, args)
    err := s.db.QueryRow(countQuery, countArgs...).Scan(&totalCount)
    if err != nil {
        return nil, 0, err
    }
    
    // Add pagination
    dataQuery += " ORDER BY al.created_at DESC"
    argCount++
    dataQuery += fmt.Sprintf(" LIMIT $%d", argCount)
    args = append(args, limit)
    
    argCount++
    dataQuery += fmt.Sprintf(" OFFSET $%d", argCount)
    args = append(args, offset)
    
    rows, err := s.db.Query(dataQuery, args...)
    if err != nil {
        return nil, 0, err
    }
    defer rows.Close()
    
    var logs []*models.AuditLog
    for rows.Next() {
        log := &models.AuditLog{}
        var username, email string
        
        err := rows.Scan(
            &log.ID, &log.UserID, &log.Action, &log.ResourceType, &log.ResourceID,
            &log.Details, &log.IPAddress, &log.UserAgent, &log.CreatedAt,
            &username, &email,
        )
        if err != nil {
            continue
        }
        
        logs = append(logs, log)
    }
    
    return logs, totalCount, nil
}

// ShareFileWithUsers allows admin to share files with specific users
func (s *AdminService) ShareFileWithUsers(fileID uuid.UUID, userIDs []uuid.UUID, adminID uuid.UUID) error {
    tx, err := s.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    for _, userID := range userIDs {
        _, err = tx.Exec(`
            INSERT INTO shared_access (resource_id, resource_type, shared_by, shared_with, permission)
            VALUES ($1, 'file', $2, $3, 'read')
            ON CONFLICT DO NOTHING
        `, fileID, adminID, userID)
        
        if err != nil {
            return err
        }
    }
    
    // Log audit
    _, err = tx.Exec(`
        INSERT INTO audit_logs (user_id, action, resource_type, resource_id, details)
        VALUES ($1, 'admin_share_file', 'file', $2, $3)
    `, adminID, fileID, models.JSONB{"shared_with": userIDs})
    
    if err != nil {
        return err
    }
    
    return tx.Commit()
}
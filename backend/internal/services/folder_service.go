package services

import (
    "database/sql"
    "errors"
    "fmt"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
)

type FolderService struct {
    db *sql.DB
}

func NewFolderService(db *sql.DB) *FolderService {
    return &FolderService{db: db}
}

func (s *FolderService) CreateFolder(userID uuid.UUID, name string, parentID *uuid.UUID) (*models.Folder, error) {
    // Check if parent folder exists and belongs to user
    if parentID != nil {
        var exists bool
        err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM folders WHERE id = $1 AND user_id = $2)", 
            *parentID, userID).Scan(&exists)
        if err != nil || !exists {
            return nil, errors.New("parent folder not found")
        }
    }
    
    folder := &models.Folder{}
    err := s.db.QueryRow(`
        INSERT INTO folders (name, user_id, parent_id)
        VALUES ($1, $2, $3)
        RETURNING id, name, user_id, parent_id, is_public, created_at, updated_at`,
        name, userID, parentID,
    ).Scan(&folder.ID, &folder.Name, &folder.UserID, &folder.ParentID, 
        &folder.IsPublic, &folder.CreatedAt, &folder.UpdatedAt)
    
    if err != nil {
        return nil, err
    }
    
    return folder, nil
}

func (s *FolderService) ListFolders(userID uuid.UUID) ([]*models.Folder, error) {
    query := `
        SELECT id, name, user_id, parent_id, is_public, created_at, updated_at
        FROM folders
        WHERE user_id = $1
        ORDER BY parent_id NULLS FIRST, name
    `
    
    rows, err := s.db.Query(query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var folders []*models.Folder
    for rows.Next() {
        folder := &models.Folder{}
        err := rows.Scan(&folder.ID, &folder.Name, &folder.UserID, &folder.ParentID,
            &folder.IsPublic, &folder.CreatedAt, &folder.UpdatedAt)
        if err != nil {
            continue
        }
        folders = append(folders, folder)
    }
    
    return s.buildFolderTree(folders), nil
}

func (s *FolderService) buildFolderTree(folders []*models.Folder) []*models.Folder {
    folderMap := make(map[uuid.UUID]*models.Folder)
    var rootFolders []*models.Folder
    
    // Create map
    for _, folder := range folders {
        folderMap[folder.ID] = folder
        folder.Children = []*models.Folder{}
    }
    
    // Build tree
    for _, folder := range folders {
        if folder.ParentID == nil {
            rootFolders = append(rootFolders, folder)
        } else if parent, exists := folderMap[*folder.ParentID]; exists {
            parent.Children = append(parent.Children, folder)
        }
    }
    
    return rootFolders
}

func (s *FolderService) UpdateFolder(userID, folderID uuid.UUID, update *models.FolderUpdate) error {
    query := "UPDATE folders SET "
    args := []interface{}{}
    argCount := 0
    
    if update.Name != "" {
        argCount++
        query += fmt.Sprintf("name = $%d, ", argCount)
        args = append(args, update.Name)
    }
    
    if update.IsPublic != nil {
        argCount++
        query += fmt.Sprintf("is_public = $%d, ", argCount)
        args = append(args, *update.IsPublic)
    }
    
    query += "updated_at = NOW() "
    argCount++
    query += fmt.Sprintf("WHERE id = $%d AND user_id = $%d", argCount, argCount+1)
    args = append(args, folderID, userID)
    
    result, err := s.db.Exec(query, args...)
    if err != nil {
        return err
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil || rowsAffected == 0 {
        return errors.New("folder not found")
    }
    
    return nil
}

func (s *FolderService) DeleteFolder(userID, folderID uuid.UUID) error {
    // Check if folder is empty (no subfolders or files)
    var hasContent bool
    err := s.db.QueryRow(`
        SELECT EXISTS(
            SELECT 1 FROM folders WHERE parent_id = $1
            UNION
            SELECT 1 FROM user_files WHERE folder_id = $1
        )`, folderID).Scan(&hasContent)
    
    if err != nil {
        return err
    }
    
    if hasContent {
        return errors.New("folder is not empty")
    }
    
    result, err := s.db.Exec("DELETE FROM folders WHERE id = $1 AND user_id = $2", folderID, userID)
    if err != nil {
        return err
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil || rowsAffected == 0 {
        return errors.New("folder not found")
    }
    
    return nil
}

func (s *FolderService) MoveFilesToFolder(userID uuid.UUID, fileIDs []uuid.UUID, folderID *uuid.UUID) error {
    // Verify folder belongs to user if provided
    if folderID != nil {
        var exists bool
        err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM folders WHERE id = $1 AND user_id = $2)", 
            *folderID, userID).Scan(&exists)
        if err != nil || !exists {
            return errors.New("folder not found")
        }
    }
    
    // Update files
    for _, fileID := range fileIDs {
        _, err := s.db.Exec(`
            UPDATE user_files 
            SET folder_id = $1 
            WHERE file_id = $2 AND user_id = $3`,
            folderID, fileID, userID,
        )
        if err != nil {
            return err
        }
    }
    
    return nil
}
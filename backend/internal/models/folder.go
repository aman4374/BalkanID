package models

import (
    "time"
    "github.com/google/uuid"
)

type Folder struct {
    ID        uuid.UUID  `json:"id" db:"id"`
    Name      string     `json:"name" db:"name"`
    UserID    uuid.UUID  `json:"user_id" db:"user_id"`
    ParentID  *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
    IsPublic  bool       `json:"is_public" db:"is_public"`
    CreatedAt time.Time  `json:"created_at" db:"created_at"`
    UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
    
    // Nested fields for responses
    Children []*Folder    `json:"children,omitempty"`
    Files    []*UserFile  `json:"files,omitempty"`
    Path     string       `json:"path,omitempty"`
}

type FolderCreate struct {
    Name     string     `json:"name" binding:"required,min=1,max=255"`
    ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

type FolderUpdate struct {
    Name     string `json:"name,omitempty"`
    IsPublic *bool  `json:"is_public,omitempty"`
}

type FolderMove struct {
    FileIDs  []uuid.UUID `json:"file_ids"`
    FolderID *uuid.UUID  `json:"folder_id"`
}
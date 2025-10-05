package models

import (
    "time"
    "github.com/google/uuid"
    "github.com/lib/pq"
)

type File struct {
    ID             uuid.UUID `json:"id" db:"id"`
    Filename       string    `json:"filename" db:"filename"`
    OriginalName   string    `json:"original_name" db:"original_name"`
    FileHash       string    `json:"file_hash" db:"file_hash"`
    FileSize       int64     `json:"file_size" db:"file_size"`
    MimeType       string    `json:"mime_type" db:"mime_type"`
    StoragePath    string    `json:"-" db:"storage_path"`
    ReferenceCount int       `json:"reference_count" db:"reference_count"`
    CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

type UserFile struct {
    ID            uuid.UUID      `json:"id" db:"id"`
    UserID        uuid.UUID      `json:"user_id" db:"user_id"`
    FileID        uuid.UUID      `json:"file_id" db:"file_id"`
    FolderID      *uuid.UUID     `json:"folder_id,omitempty" db:"folder_id"`
    IsOwner       bool           `json:"is_owner" db:"is_owner"`
    IsPublic      bool           `json:"is_public" db:"is_public"`
    DownloadCount int            `json:"download_count" db:"download_count"`
    Tags          pq.StringArray `json:"tags" db:"tags"`
    UploadedAt    time.Time      `json:"uploaded_at" db:"uploaded_at"`
    
    // Joined fields
    File     *File   `json:"file,omitempty"`
    Uploader *User   `json:"uploader,omitempty"`
}

// type Folder struct {
//     ID        uuid.UUID  `json:"id" db:"id"`
//     Name      string     `json:"name" db:"name"`
//     UserID    uuid.UUID  `json:"user_id" db:"user_id"`
//     ParentID  *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
//     IsPublic  bool       `json:"is_public" db:"is_public"`
//     CreatedAt time.Time  `json:"created_at" db:"created_at"`
//     UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
// }
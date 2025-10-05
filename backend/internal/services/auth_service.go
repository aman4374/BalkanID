package services

import (
    "database/sql"
    "errors"
    "github.com/google/uuid"
    "github.com/aman4374/filevault/internal/models"
    "github.com/aman4374/filevault/internal/utils"
)

type AuthService struct {
    db        *sql.DB
    jwtSecret string
}

func NewAuthService(db *sql.DB, jwtSecret string) *AuthService {
    return &AuthService{db: db, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(reg *models.UserRegistration) (*models.User, error) {
    // Check if user exists
    var exists bool
    err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 OR username = $2)", 
        reg.Email, reg.Username).Scan(&exists)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, errors.New("user already exists")
    }
    
    // Hash password
    hashedPassword, err := utils.HashPassword(reg.Password)
    if err != nil {
        return nil, err
    }
    
    // Create user
    user := &models.User{}
    err = s.db.QueryRow(`
        INSERT INTO users (email, username, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id, email, username, is_admin, storage_used, storage_quota, created_at, updated_at`,
        reg.Email, reg.Username, hashedPassword,
    ).Scan(&user.ID, &user.Email, &user.Username, &user.IsAdmin, 
        &user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
    
    if err != nil {
        return nil, err
    }
    
    return user, nil
}

func (s *AuthService) Login(login *models.UserLogin) (string, *models.User, error) {
    user := &models.User{}
    err := s.db.QueryRow(`
        SELECT id, email, username, password_hash, is_admin, storage_used, storage_quota, created_at, updated_at
        FROM users WHERE email = $1`,
        login.Email,
    ).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.IsAdmin,
        &user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
    
    if err != nil {
        if err == sql.ErrNoRows {
            return "", nil, errors.New("invalid credentials")
        }
        return "", nil, err
    }
    
    // Check password
    if !utils.CheckPasswordHash(login.Password, user.PasswordHash) {
        return "", nil, errors.New("invalid credentials")
    }
    
    // Generate JWT
    token, err := utils.GenerateJWT(user.ID, user.Email, user.Username, user.IsAdmin, s.jwtSecret)
    if err != nil {
        return "", nil, err
    }
    
    user.PasswordHash = "" // Don't send password hash
    return token, user, nil
}

func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
    user := &models.User{}
    err := s.db.QueryRow(`
        SELECT id, email, username, is_admin, storage_used, storage_quota, created_at, updated_at
        FROM users WHERE id = $1`,
        userID,
    ).Scan(&user.ID, &user.Email, &user.Username, &user.IsAdmin,
        &user.StorageUsed, &user.StorageQuota, &user.CreatedAt, &user.UpdatedAt)
    
    if err != nil {
        return nil, err
    }
    
    return user, nil
}
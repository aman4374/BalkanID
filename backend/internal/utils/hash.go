package utils

import (
    "crypto/sha256"
    "encoding/hex"
    "io"
    "golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
    return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}

func CalculateFileHash(reader io.Reader) (string, error) {
    hash := sha256.New()
    if _, err := io.Copy(hash, reader); err != nil {
        return "", err
    }
    return hex.EncodeToString(hash.Sum(nil)), nil
}
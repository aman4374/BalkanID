package utils

import (
    "bytes"
    "errors"
    "io"
    "net/http"
)

// ValidateMimeType validates if file content matches declared MIME type
func ValidateMimeType(reader io.Reader, declaredMimeType string) (bool, error) {
    // Read first 512 bytes for detection
    buf := make([]byte, 512)
    n, err := reader.Read(buf)
    if err != nil && err != io.EOF {
        return false, err
    }
    
    // Detect content type
    detectedType := http.DetectContentType(buf[:n])
    
    // Reset reader if it's a seeker
    if seeker, ok := reader.(io.Seeker); ok {
        seeker.Seek(0, 0)
    }
    
    // Compare types (basic comparison, can be enhanced)
    if declaredMimeType == "" {
        return true, nil
    }
    
    // Extract main type for comparison
    declaredMain := getMainType(declaredMimeType)
    detectedMain := getMainType(detectedType)
    
    return declaredMain == detectedMain, nil
}

func getMainType(mimeType string) string {
    for i, c := range mimeType {
        if c == '/' {
            return mimeType[:i]
        }
    }
    return mimeType
}

// ValidateFileSize validates if file size is within limits
func ValidateFileSize(size int64, maxSize int64) error {
    if size > maxSize {
        return errors.New("file size exceeds maximum allowed size")
    }
    if size == 0 {
        return errors.New("file is empty")
    }
    return nil
}

// ValidateFileExtension checks if file extension is allowed
func ValidateFileExtension(filename string, allowedExtensions []string) bool {
    if len(allowedExtensions) == 0 {
        return true // No restrictions
    }
    
    for _, ext := range allowedExtensions {
        if bytes.HasSuffix([]byte(filename), []byte(ext)) {
            return true
        }
    }
    return false
}

// GetFileExtension extracts file extension
func GetFileExtension(filename string) string {
    for i := len(filename) - 1; i >= 0; i-- {
        if filename[i] == '.' {
            return filename[i:]
        }
    }
    return ""
}

// SanitizeFilename removes potentially dangerous characters from filename
func SanitizeFilename(filename string) string {
    // Remove path separators and other dangerous characters
    dangerousChars := []string{"/", "\\", "..", "~", "|", ">", "<", "&", "$", "`"}
    result := filename
    
    for _, char := range dangerousChars {
        result = replaceAll(result, char, "_")
    }
    
    if result == "" {
        result = "unnamed_file"
    }
    
    return result
}

func replaceAll(s, old, new string) string {
    if old == "" {
        return s
    }
    result := ""
    for i := 0; i < len(s); {
        if i+len(old) <= len(s) && s[i:i+len(old)] == old {
            result += new
            i += len(old)
        } else {
            result += string(s[i])
            i++
        }
    }
    return result
}
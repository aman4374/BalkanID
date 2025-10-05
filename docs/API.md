# 📚 REST API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
The API uses JWT (JSON Web Token) for authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

## Response Format
All responses follow this structure:
```json
{
  "success": true,
  "data": {},
  "message": "Success message",
  "errors": []
}
```

## Error Codes
| Code | Description |
|------|-------------|
| 200 | OK |
| 201 | Created |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 429 | Too Many Requests |
| 500 | Internal Server Error |

---

## Authentication Endpoints

### Register User
```http
POST /auth/register
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123!",
  "full_name": "John Doe"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "full_name": "John Doe",
    "role": "user",
    "storage_quota": 104857600,
    "storage_used": 0,
    "created_at": "2024-09-21T10:00:00Z"
  },
  "message": "Registration successful"
}
```

**Validation Rules:**
- Email: Valid email format, unique
- Password: Minimum 8 characters, 1 uppercase, 1 number, 1 special character
- Full Name: 2-100 characters

### Login
```http
POST /auth/login
```

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123!"
}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 86400,
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "email": "user@example.com",
      "full_name": "John Doe",
      "role": "user"
    }
  },
  "message": "Login successful"
}
```

### Refresh Token
```http
POST /auth/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 86400
  }
}
```

### Logout
```http
POST /auth/logout
```

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200):**
```json
{
  "success": true,
  "message": "Logout successful"
}
```

---

## File Management Endpoints

### Upload Files
```http
POST /files/upload
```

**Headers:**
```
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

**Request Body (FormData):**
```
files: (binary) - Multiple files can be uploaded
folder_id: (string, optional) - Parent folder ID
tags: (string, optional) - Comma-separated tags
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "uploaded_files": [
      {
        "id": "file-uuid-1",
        "filename": "document.pdf",
        "size": 1048576,
        "mime_type": "application/pdf",
        "hash": "sha256-hash",
        "is_duplicate": false,
        "uploaded_at": "2024-09-21T10:00:00Z"
      }
    ],
    "duplicates": [
      {
        "filename": "duplicate.pdf",
        "existing_file_id": "existing-file-uuid",
        "saved_space": 2097152
      }
    ],
    "total_uploaded": 1,
    "total_duplicates": 1,
    "space_saved": 2097152
  },
  "message": "Files uploaded successfully"
}
```

### List Files
```http
GET /files
```

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number (default: 1) |
| limit | int | Items per page (default: 20, max: 100) |
| folder_id | string | Filter by folder |
| sort | string | Sort field (name, size, uploaded_at) |
| order | string | Sort order (asc, desc) |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "files": [
      {
        "id": "file-uuid",
        "filename": "document.pdf",
        "size": 1048576,
        "mime_type": "application/pdf",
        "folder_id": "folder-uuid",
        "folder_path": "/documents",
        "is_public": false,
        "download_count": 5,
        "uploaded_at": "2024-09-21T10:00:00Z",
        "updated_at": "2024-09-21T10:00:00Z",
        "tags": ["important", "work"]
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 100,
      "total_pages": 5
    }
  }
}
```

### Get File Details
```http
GET /files/:id
```

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "file-uuid",
    "filename": "document.pdf",
    "size": 1048576,
    "mime_type": "application/pdf",
    "hash": "sha256-hash",
    "folder_id": "folder-uuid",
    "folder_path": "/documents",
    "is_public": false,
    "download_count": 5,
    "owner": {
      "id": "user-uuid",
      "email": "user@example.com",
      "full_name": "John Doe"
    },
    "uploaded_at": "2024-09-21T10:00:00Z",
    "updated_at": "2024-09-21T10:00:00Z",
    "shared_with": [
      {
        "user_id": "user-uuid-2",
        "email": "shared@example.com",
        "permission": "view",
        "shared_at": "2024-09-21T11:00:00Z"
      }
    ],
    "tags": ["important", "work"],
    "deduplication_info": {
      "is_duplicate": false,
      "reference_count": 3,
      "space_saved": 2097152
    }
  }
}
```

### Download File
```http
GET /files/:id/download
```

**Headers:**
```
Authorization: Bearer <token> (optional for public files)
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| token | string | Public share token (for public files) |

**Response (200):**
```
Binary file content with appropriate headers:
Content-Type: <mime-type>
Content-Disposition: attachment; filename="<filename>"
Content-Length: <file-size>
```

### Delete File
```http
DELETE /files/:id
```

**Headers:**
```
Authorization: Bearer <token>
```

**Response (200):**
```json
{
  "success": true,
  "message": "File deleted successfully",
  "data": {
    "space_freed": 1048576,
    "was_last_reference": true
  }
}
```

### Share File
```http
POST /files/:id/share
```

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "visibility": "public|private",
  "shared_with_users": [
    {
      "user_id": "user-uuid",
      "permission": "view|download"
    }
  ],
  "expires_at": "2024-12-31T23:59:59Z"
}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "file_id": "file-uuid",
    "public_url": "https://filevault.com/public/abc123",
    "share_token": "abc123",
    "visibility": "public",
    "shared_with": [
      {
        "user_id": "user-uuid",
        "email": "user@example.com",
        "permission": "view"
      }
    ],
    "expires_at": "2024-12-31T23:59:59Z"
  }
}
```

### Search Files
```http
GET /files/search
```

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| q | string | Search query (filename) |
| mime_type | string | Filter by MIME type |
| min_size | int | Minimum file size (bytes) |
| max_size | int | Maximum file size (bytes) |
| from_date | string | Upload date from (ISO 8601) |
| to_date | string | Upload date to (ISO 8601) |
| tags | string | Comma-separated tags |
| uploader | string | Filter by uploader email |
| page | int | Page number |
| limit | int | Items per page |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "results": [
      {
        "id": "file-uuid",
        "filename": "document.pdf",
        "size": 1048576,
        "mime_type": "application/pdf",
        "relevance_score": 0.95,
        "highlighted_name": "<mark>document</mark>.pdf",
        "uploaded_at": "2024-09-21T10:00:00Z"
      }
    ],
    "facets": {
      "mime_types": [
        {"type": "application/pdf", "count": 45},
        {"type": "image/jpeg", "count": 32}
      ],
      "size_ranges": [
        {"range": "0-1MB", "count": 23},
        {"range": "1-10MB", "count": 54}
      ]
    },
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 100
    }
  }
}
```

---

## Folder Management Endpoints

### Create Folder
```http
POST /folders
```

**Request Body:**
```json
{
  "name": "Documents",
  "parent_id": "parent-folder-uuid"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "folder-uuid",
    "name": "Documents",
    "parent_id": "parent-folder-uuid",
    "path": "/root/Documents",
    "created_at": "2024-09-21T10:00:00Z"
  }
}
```

### List Folders
```http
GET /folders
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "folders": [
      {
        "id": "folder-uuid",
        "name": "Documents",
        "parent_id": null,
        "path": "/Documents",
        "file_count": 10,
        "total_size": 10485760,
        "created_at": "2024-09-21T10:00:00Z",
        "children": []
      }
    ]
  }
}
```

### Delete Folder
```http
DELETE /folders/:id
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| recursive | bool | Delete folder and all contents |

**Response (200):**
```json
{
  "success": true,
  "message": "Folder deleted successfully",
  "data": {
    "files_deleted": 5,
    "space_freed": 5242880
  }
}
```

---

## Statistics Endpoints

### User Statistics
```http
GET /statistics/user
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "storage": {
      "used": 52428800,
      "quota": 104857600,
      "percentage": 50,
      "original_size": 78643200,
      "deduplicated_size": 52428800,
      "savings": 26214400,
      "savings_percentage": 33.33
    },
    "files": {
      "total": 45,
      "by_type": {
        "documents": 20,
        "images": 15,
        "videos": 5,
        "others": 5
      }
    },
    "activity": {
      "uploads_today": 5,
      "uploads_this_week": 23,
      "uploads_this_month": 89,
      "total_downloads": 234,
      "shared_files": 12
    }
  }
}
```

---

## Admin Endpoints

### Admin Dashboard
```http
GET /admin/dashboard
```

**Required Role:** Admin

**Response (200):**
```json
{
  "success": true,
  "data": {
    "overview": {
      "total_users": 1234,
      "total_files": 5678,
      "total_storage": 1099511627776,
      "total_savings": 274877906944,
      "deduplication_ratio": 0.25
    },
    "recent_activity": [
      {
        "type": "upload",
        "user": "user@example.com",
        "filename": "document.pdf",
        "timestamp": "2024-09-21T10:00:00Z"
      }
    ],
    "top_users": [
      {
        "id": "user-uuid",
        "email": "user@example.com",
        "storage_used": 52428800,
        "file_count": 123
      }
    ],
    "storage_trends": {
      "daily": [...],
      "weekly": [...],
      "monthly": [...]
    }
  }
}
```

### List All Users
```http
GET /admin/users
```

**Required Role:** Admin

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| limit | int | Items per page |
| search | string | Search by email/name |
| sort | string | Sort field |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "users": [
      {
        "id": "user-uuid",
        "email": "user@example.com",
        "full_name": "John Doe",
        "role": "user",
        "storage_used": 52428800,
        "storage_quota": 104857600,
        "file_count": 45,
        "created_at": "2024-09-21T10:00:00Z",
        "last_login": "2024-09-21T15:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 1234
    }
  }
}
```

### Audit Logs
```http
GET /admin/audit-logs
```

**Required Role:** Admin

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| user_id | string | Filter by user |
| action | string | Filter by action type |
| from_date | string | Start date |
| to_date | string | End date |
| page | int | Page number |
| limit | int | Items per page |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "logs": [
      {
        "id": "log-uuid",
        "user_id": "user-uuid",
        "user_email": "user@example.com",
        "action": "file.upload",
        "details": {
          "filename": "document.pdf",
          "size": 1048576,
          "file_id": "file-uuid"
        },
        "ip_address": "192.168.1.1",
        "user_agent": "Mozilla/5.0...",
        "timestamp": "2024-09-21T10:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 50,
      "total": 10000
    }
  }
}
```

---

## Rate Limiting

The API implements rate limiting to prevent abuse:

- **Default Rate**: 2 requests per second per user
- **Burst Limit**: 10 requests
- **Headers Returned**:
  - `X-RateLimit-Limit`: Maximum requests allowed
  - `X-RateLimit-Remaining`: Requests remaining
  - `X-RateLimit-Reset`: Unix timestamp when limit resets

**Rate Limit Exceeded Response (429):**
```json
{
  "success": false,
  "message": "Rate limit exceeded",
  "errors": [
    {
      "code": "RATE_LIMIT_EXCEEDED",
      "detail": "Too many requests. Please retry after 1 second."
    }
  ]
}
```

---

## Webhooks (Optional)

### Configure Webhook
```http
POST /webhooks
```

**Request Body:**
```json
{
  "url": "https://your-server.com/webhook",
  "events": ["file.uploaded", "file.deleted", "file.shared"],
  "secret": "your-webhook-secret"
}
```

### Webhook Payload
```json
{
  "event": "file.uploaded",
  "timestamp": "2024-09-21T10:00:00Z",
  "data": {
    "file_id": "file-uuid",
    "filename": "document.pdf",
    "user_id": "user-uuid"
  },
  "signature": "hmac-sha256-signature"
}
```

---

## Testing with cURL

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Test123!@#",
    "full_name": "Test User"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Test123!@#"
  }'
```

### Upload File
```bash
curl -X POST http://localhost:8080/api/v1/files/upload \
  -H "Authorization: Bearer <your-token>" \
  -F "files=@/path/to/file.pdf" \
  -F "folder_id=folder-uuid"
```

### Search Files
```bash
curl -X GET "http://localhost:8080/api/v1/files/search?q=document&mime_type=application/pdf" \
  -H "Authorization: Bearer <your-token>"
```

---

## Postman Collection

Import the following collection for easy API testing:

[Download Postman Collection](./postman_collection.json)

---

## SDK Examples

### JavaScript/TypeScript
```typescript
import axios from 'axios';

const api = axios.create({
  baseURL: 'http://localhost:8080/api/v1',
  headers: {
    'Content-Type': 'application/json'
  }
});

// Add auth token
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Upload file
async function uploadFile(file: File) {
  const formData = new FormData();
  formData.append('files', file);
  
  const response = await api.post('/files/upload', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  });
  
  return response.data;
}
```

### Python
```python
import requests

class FileVaultAPI:
    def __init__(self, base_url='http://localhost:8080/api/v1'):
        self.base_url = base_url
        self.session = requests.Session()
    
    def login(self, email, password):
        response = self.session.post(
            f'{self.base_url}/auth/login',
            json={'email': email, 'password': password}
        )
        data = response.json()
        self.session.headers['Authorization'] = f"Bearer {data['data']['access_token']}"
        return data
    
    def upload_file(self, file_path):
        with open(file_path, 'rb') as f:
            files = {'files': f}
            response = self.session.post(
                f'{self.base_url}/files/upload',
                files=files
            )
        return response.json()
```

---

# 🗄️ Secure File Vault System

A production-grade secure file storage system with advanced deduplication, sharing capabilities, and comprehensive admin features. Built with Go, React, and PostgreSQL.

[![Go Version](https://img.shields.io/badge/Go-1.21-00ADD8?style=flat&logo=go)](https://go.dev/)
[![React Version](https://img.shields.io/badge/React-18.2-61DAFB?style=flat&logo=react)](https://reactjs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-316192?style=flat&logo=postgresql)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker)](https://www.docker.com/)

## 🌟 Features

### Core Functionality
- **🔐 Secure Authentication**: JWT-based authentication with role-based access control
- **📁 File Management**: Upload, download, delete with drag-and-drop support
- **🔄 Smart Deduplication**: Content-hash based deduplication using SHA-256
- **🔍 Advanced Search**: Multi-parameter search with filters (MIME type, size, date, tags)
- **📊 Storage Analytics**: Real-time storage statistics and savings tracking
- **🔗 File Sharing**: Public/private sharing with download tracking
- **📂 Folder Organization**: Hierarchical folder structure for file organization
- **⚡ Rate Limiting**: Configurable per-user API rate limits
- **💾 Storage Quotas**: Per-user storage quota management

### Admin Features
- **📈 Admin Dashboard**: Comprehensive analytics and user management
- **📊 Usage Statistics**: System-wide storage and user activity tracking
- **🔍 Audit Logs**: Complete activity tracking for compliance
- **👥 User Management**: View and manage all users and their files

### Technical Highlights
- **🚀 High Performance**: Optimized queries with database indexing
- **🔒 Security First**: Input validation, MIME type verification, SQL injection prevention
- **📦 Containerized**: Docker-based deployment for consistency
- **📖 Well Documented**: Comprehensive API documentation with OpenAPI/Swagger
- **✅ Testing**: Unit tests, integration tests, and UAT automation

## System Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        Browser[Web Browser]
        Mobile[Mobile App]
    end
    
    subgraph "Presentation Layer"
        React[React Frontend]
        Nginx[Nginx Server]
    end
    
    subgraph "API Gateway"
        RateLimit[Rate Limiter]
        Auth[Auth Middleware]
        CORS[CORS Handler]
    end
    
    subgraph "Application Layer"
        API[REST API]
        FileService[File Service]
        AuthService[Auth Service]
        AdminService[Admin Service]
        SearchService[Search Service]
    end
    
    subgraph "Data Layer"
        PostgreSQL[(PostgreSQL)]
        FileStorage[File System]
        Cache[Redis Cache]
    end
    
    Browser --> Nginx
    Mobile --> API
    Nginx --> React
    React --> RateLimit
    RateLimit --> Auth
    Auth --> CORS
    CORS --> API
    API --> FileService
    API --> AuthService
    API --> AdminService
    API --> SearchService
    FileService --> FileStorage
    FileService --> PostgreSQL
    AuthService --> PostgreSQL
    AdminService --> PostgreSQL
    SearchService --> PostgreSQL
    API --> Cache
```


## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Git
- Node.js 18+ (for local development)
- Go 1.21+ (for local development)

### 🐳 Docker Setup (Recommended)

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/file-vault.git
cd file-vault
```

2. **Set up environment variables**
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. **Start with Docker Compose**
```bash
# Development mode with hot-reload
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up

# Production mode
docker-compose up --build
```

4. **Access the application**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- API Documentation: http://localhost:8080/swagger
- Database Admin: http://localhost:8090 (Adminer)

### 💻 Local Development Setup

#### Backend Setup
```bash
cd backend

# Install dependencies
go mod download

# Set up environment
cp .env.example .env

# Run database migrations
go run cmd/migrate/main.go up

# Start the server
go run cmd/server/main.go

# Or use Air for hot-reload
air
```

#### Frontend Setup
```bash
cd frontend

# Install dependencies
npm install

# Set up environment
cp .env.example .env

# Start development server
npm run dev
```

#### Database Setup
```bash
# Using Docker for PostgreSQL
docker run --name filevault-db \
  -e POSTGRES_USER=filevault_user \
  -e POSTGRES_PASSWORD=your_password \
  -e POSTGRES_DB=filevault_db \
  -p 5432:5432 \
  -d postgres:15-alpine

# Run migrations
cd backend
go run cmd/migrate/main.go up
```

## 📖 API Documentation

### Authentication Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Register new user |
| POST | `/api/v1/auth/login` | User login |
| POST | `/api/v1/auth/refresh` | Refresh JWT token |
| POST | `/api/v1/auth/logout` | User logout |

### File Management Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/files/upload` | Upload single/multiple files |
| GET | `/api/v1/files` | List user files |
| GET | `/api/v1/files/:id` | Get file details |
| GET | `/api/v1/files/:id/download` | Download file |
| DELETE | `/api/v1/files/:id` | Delete file |
| POST | `/api/v1/files/:id/share` | Share file |
| GET | `/api/v1/files/search` | Search files |

### Admin Endpoints
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/admin/dashboard` | Admin dashboard data |
| GET | `/api/v1/admin/users` | List all users |
| GET | `/api/v1/admin/files` | List all files |
| GET | `/api/v1/admin/statistics` | System statistics |
| GET | `/api/v1/admin/audit-logs` | View audit logs |

Full API documentation available at `/swagger` when running the backend.

## 🧪 Testing

### Run Tests
```bash
# Backend tests
cd backend
go test ./... -v

# Frontend tests
cd frontend
npm run test
npm run test:e2e  # End-to-end tests

# Run all tests with Docker
docker-compose -f docker-compose.test.yml up
```

### UAT Checklist
- ✅ User registration and login
- ✅ File upload (single and multiple)
- ✅ File deduplication verification
- ✅ File download
- ✅ File deletion with permission checks
- ✅ Search functionality
- ✅ Storage quota enforcement
- ✅ Rate limiting verification
- ✅ Admin dashboard access

## 📁 Project Structure

```
file-vault/
├── backend/                 # Go backend application
│   ├── cmd/                # Entry points
│   ├── internal/           # Internal packages
│   ├── migrations/         # Database migrations
│   └── storage/           # File storage directory
├── frontend/              # React frontend application
│   ├── src/              # Source code
│   └── public/           # Static assets
├── docs/                 # Documentation
├── scripts/              # Utility scripts
├── docker-compose.yml    # Docker configuration
└── README.md            # This file
```

## 🔧 Configuration

### Environment Variables

#### Backend (.env)
```env
# Server Configuration
PORT=8080
GIN_MODE=release

# Database
DATABASE_URL=postgresql://user:password@localhost:5432/filevault?sslmode=disable

# JWT Configuration
JWT_SECRET=your-super-secret-key
JWT_EXPIRY=24h

# Storage
STORAGE_PATH=./storage/files
MAX_FILE_SIZE=10485760  # 10MB in bytes
STORAGE_QUOTA=104857600 # 100MB per user

# Rate Limiting
RATE_LIMIT=2  # requests per second

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

#### Frontend (.env)
```env
VITE_API_URL=http://localhost:8080/api/v1
VITE_MAX_FILE_SIZE=10485760
VITE_ENABLE_ANALYTICS=false
```

## 🚢 Deployment

### Docker Deployment
```bash
# Build and run production containers
docker-compose -f docker-compose.prod.yml up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Cloud Deployment (Azure)
Detailed Azure deployment guide available in [docs/AZURE_DEPLOYMENT.md](docs/AZURE_DEPLOYMENT.md)

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request



## 🙏 Acknowledgments

- Built for BalkanID Full Stack Engineering Internship
- Inspired by modern cloud storage solutions
- Special thanks to the open-source community

## 📧 Contact

For questions or support, please reach out to [amantrivedi4374@gmail.com](mailto:amantrivedi4374@gmail.com)

---
Built with ❤️ using Go, React, and PostgreSQL

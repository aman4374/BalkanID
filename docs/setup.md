# 📋 Detailed Setup Instructions

## Table of Contents
- [Prerequisites](#prerequisites)
- [Docker Setup](#docker-setup)
- [Local Development Setup](#local-development-setup)
- [Database Setup](#database-setup)
- [Running the Application](#running-the-application)
- [Troubleshooting](#troubleshooting)

## Prerequisites

### Required Software
- **Git**: Version control system
- **Docker**: Version 20.10+ 
- **Docker Compose**: Version 2.0+
- **Node.js**: Version 18+ (for local development)
- **Go**: Version 1.21+ (for local development)
- **PostgreSQL**: Version 15+ (if not using Docker)

### System Requirements
- **OS**: Windows 10/11, macOS 10.15+, or Linux
- **RAM**: Minimum 4GB (8GB recommended)
- **Disk Space**: At least 2GB free space

## Docker Setup (Recommended)

### 1. Clone the Repository
```bash
git clone https://github.com/yourusername/file-vault.git
cd file-vault
```

### 2. Environment Configuration

Create environment file:
```bash
cp .env.example .env
```

Edit `.env` file:
```env
# Database
DB_USER=filevault_user
DB_PASSWORD=secure_password_123
DB_NAME=filevault_db

# JWT
JWT_SECRET=change-this-to-a-secure-random-string

# Storage
MAX_FILE_SIZE=10485760
STORAGE_QUOTA=104857600
```

### 3. Build and Start Services

#### Development Mode (with hot-reload)
```bash
# Start all services
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up

# Or run in background
docker-compose -f docker-compose.yml -f docker-compose.dev.yml up -d

# View logs
docker-compose logs -f backend
docker-compose logs -f frontend
```

#### Production Mode
```bash
# Build and start
docker-compose up --build

# Run in background
docker-compose up -d
```

### 4. Verify Installation
```bash
# Check if services are running
docker-compose ps

# Test backend health
curl http://localhost:8080/health

# Test frontend
open http://localhost:3000
```

### 5. Database Migrations

Migrations run automatically on startup. To run manually:
```bash
# Enter backend container
docker-compose exec backend sh

# Run migrations
migrate -path ./migrations -database $DATABASE_URL up
```

## Local Development Setup

### Backend Setup

#### 1. Install Go Dependencies
```bash
cd backend

# Download dependencies
go mod download

# Install development tools
go install github.com/air-verse/air@latest
go install github.com/swaggo/swag/cmd/swag@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

#### 2. Configure Environment
```bash
cp .env.example .env
```

Edit `backend/.env`:
```env
PORT=8080
DATABASE_URL=postgresql://filevault_user:password@localhost:5432/filevault_db?sslmode=disable
JWT_SECRET=your-secret-key-here
STORAGE_PATH=./storage
MAX_FILE_SIZE=10485760
RATE_LIMIT=2
STORAGE_QUOTA=104857600
```

#### 3. Setup PostgreSQL Database
```bash
# Using Docker
docker run --name filevault-postgres \
  -e POSTGRES_USER=filevault_user \
  -e POSTGRES_PASSWORD=password \
  -e POSTGRES_DB=filevault_db \
  -p 5432:5432 \
  -d postgres:15-alpine

# Or using local PostgreSQL
createuser filevault_user
createdb -O filevault_user filevault_db
```

#### 4. Run Database Migrations
```bash
# Using migrate CLI
migrate -path ./migrations \
  -database "postgresql://filevault_user:password@localhost:5432/filevault_db?sslmode=disable" \
  up

# Or using Go
go run cmd/migrate/main.go up
```

#### 5. Generate API Documentation
```bash
swag init -g cmd/server/main.go -o ./docs
```

#### 6. Start Backend Server
```bash
# Using Air (hot-reload)
air

# Or directly
go run cmd/server/main.go
```

### Frontend Setup

#### 1. Install Node Dependencies
```bash
cd frontend

# Install dependencies
npm install

# Or using yarn
yarn install
```

#### 2. Configure Environment
```bash
cp .env.example .env
```

Edit `frontend/.env`:
```env
VITE_API_URL=http://localhost:8080/api/v1
VITE_MAX_FILE_SIZE=10485760
```

#### 3. Start Development Server
```bash
# Using npm
npm run dev

# Or using yarn
yarn dev
```

#### 4. Build for Production
```bash
# Build
npm run build

# Preview production build
npm run preview
```

## Database Setup

### PostgreSQL Installation

#### macOS
```bash
brew install postgresql@15
brew services start postgresql@15
```

#### Ubuntu/Debian
```bash
sudo apt update
sudo apt install postgresql-15 postgresql-contrib
sudo systemctl start postgresql
```

#### Windows
Download and install from [PostgreSQL official website](https://www.postgresql.org/download/windows/)

### Database Creation
```sql
-- Connect to PostgreSQL
psql -U postgres

-- Create user
CREATE USER filevault_user WITH PASSWORD 'your_password';

-- Create database
CREATE DATABASE filevault_db OWNER filevault_user;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE filevault_db TO filevault_user;

-- Exit
\q
```

### Running Migrations

#### Using Migrate CLI
```bash
# Install migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Run migrations up
migrate -path backend/migrations \
  -database "postgresql://filevault_user:password@localhost:5432/filevault_db?sslmode=disable" \
  up

# Rollback migrations
migrate -path backend/migrations \
  -database "postgresql://filevault_user:password@localhost:5432/filevault_db?sslmode=disable" \
  down 1
```

#### Using Docker
```bash
docker run -v ./backend/migrations:/migrations --network host migrate/migrate \
  -path=/migrations \
  -database "postgresql://filevault_user:password@localhost:5432/filevault_db?sslmode=disable" \
  up
```

## Running the Application

### Start All Services
```bash
# Docker Compose (recommended)
docker-compose up

# Access points:
# - Frontend: http://localhost:3000
# - Backend API: http://localhost:8080
# - API Docs: http://localhost:8080/swagger
# - Database Admin: http://localhost:8090
```

### Default Credentials
- **Admin User**: admin@filevault.com / admin123
- **Test User**: user@filevault.com / user123

### Health Checks
```bash
# Backend health
curl http://localhost:8080/health

# Frontend health
curl http://localhost:3000

# Database connection
docker exec filevault-db pg_isready
```

## Troubleshooting

### Common Issues

#### Port Already in Use
```bash
# Find process using port
lsof -i :8080  # macOS/Linux
netstat -ano | findstr :8080  # Windows

# Kill process
kill -9 <PID>  # macOS/Linux
taskkill /PID <PID> /F  # Windows
```

#### Database Connection Failed
```bash
# Check PostgreSQL is running
docker ps | grep postgres

# Test connection
psql -h localhost -U filevault_user -d filevault_db

# Check logs
docker logs filevault-db
```

#### Migration Errors
```bash
# Check migration status
migrate -path backend/migrations \
  -database $DATABASE_URL \
  version

# Force version
migrate -path backend/migrations \
  -database $DATABASE_URL \
  force <version>
```

#### Docker Issues
```bash
# Clean Docker cache
docker system prune -a

# Rebuild containers
docker-compose down
docker-compose up --build

# Reset volumes
docker-compose down -v
docker-compose up
```

### Logs and Debugging

#### View Logs
```bash
# All services
docker-compose logs

# Specific service
docker-compose logs backend
docker-compose logs frontend
docker-compose logs postgres

# Follow logs
docker-compose logs -f backend
```

#### Debug Mode
```bash
# Backend debug mode
GIN_MODE=debug go run cmd/server/main.go

# Frontend debug mode
npm run dev -- --debug
```


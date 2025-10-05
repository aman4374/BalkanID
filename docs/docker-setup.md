# Docker Setup Guide - File Vault Application

## Prerequisites
- Docker installed on your local machine
- Docker Hub account (optional for local development)
- Azure Container Registry (for production deployment)

## Part 1: Docker Configuration Files

### Backend Dockerfile
Create `Dockerfile` in your backend directory:

```dockerfile
# Use official Golang image as builder
FROM golang:1.21-alpine AS builder

# Set working directory
WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Start a new stage from scratch
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create app directory
WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./main"]
```

### Frontend Dockerfile
Create `Dockerfile` in your frontend directory:

```dockerfile
# Build stage
FROM node:18-alpine AS builder

# Set working directory
WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies
RUN npm ci --only=production

# Copy source code
COPY . .

# Build the application
RUN npm run build

# Production stage
FROM nginx:alpine

# Copy built assets from builder stage
COPY --from=builder /app/dist /usr/share/nginx/html

# Copy nginx configuration
COPY nginx.conf /etc/nginx/conf.d/default.conf

# Expose port
EXPOSE 80

# Start nginx
CMD ["nginx", "-g", "daemon off;"]
```

### Nginx Configuration
Create `nginx.conf` in your frontend directory:

```nginx
server {
    listen 80;
    server_name localhost;
    root /usr/share/nginx/html;
    index index.html;

    # Handle client-side routing
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API proxy (if needed for development)
    location /api/ {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # Security headers
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
}
```

## Part 2: CI/CD Pipeline Configuration

### GitHub Actions Workflow
Create `.github/workflows/deploy.yml`:

```yaml
name: Build and Deploy to Azure

on:
  push:
    branches: [ main ]
  workflow_dispatch:

jobs:
  build-backend:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v2
    
    - name: Login to Azure Container Registry
      uses: docker/login-action@v2
      with:
        registry: ${{ secrets.AZURE_REGISTRY_URL }}
        username: ${{ secrets.AZURE_REGISTRY_USERNAME }}
        password: ${{ secrets.AZURE_REGISTRY_PASSWORD }}
    
    - name: Build and push backend Docker image
      uses: docker/build-push-action@v4
      with:
        context: ./backend
        push: true
        tags: ${{ secrets.AZURE_REGISTRY_URL }}/filevault-backend:${{ github.sha }}
        build-args: |
          DB_HOST=${{ secrets.DB_HOST }}
          DB_USER=${{ secrets.DB_USER }}
          DB_PASSWORD=${{ secrets.DB_PASSWORD }}
          DB_NAME=${{ secrets.DB_NAME }}
          JWT_SECRET=${{ secrets.JWT_SECRET }}
          STORAGE_CONNECTION_STRING=${{ secrets.STORAGE_CONNECTION_STRING }}

  build-frontend:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v2
    
    - name: Login to Azure Container Registry
      uses: docker/login-action@v2
      with:
        registry: ${{ secrets.AZURE_REGISTRY_URL }}
        username: ${{ secrets.AZURE_REGISTRY_USERNAME }}
        password: ${{ secrets.AZURE_REGISTRY_PASSWORD }}
    
    - name: Build and push frontend Docker image
      uses: docker/build-push-action@v4
      with:
        context: ./frontend
        push: true
        tags: ${{ secrets.AZURE_REGISTRY_URL }}/filevault-frontend:${{ github.sha }}
        build-args: |
          VITE_API_URL=https://${{ secrets.AZURE_BACKEND_APP_NAME }}.azurewebsites.net/api/v1

  deploy-backend:
    runs-on: ubuntu-latest
    needs: build-backend
    steps:
    - name: Deploy to Azure Web App
      uses: azure/webapps-deploy@v2
      with:
        app-name: ${{ secrets.AZURE_BACKEND_APP_NAME }}
        publish-profile: ${{ secrets.AZURE_WEBAPP_PUBLISH_PROFILE_BACKEND }}
        images: ${{ secrets.AZURE_REGISTRY_URL }}/filevault-backend:${{ github.sha }}

  deploy-frontend:
    runs-on: ubuntu-latest
    needs: build-frontend
    steps:
    - name: Deploy to Azure Web App
      uses: azure/webapps-deploy@v2
      with:
        app-name: ${{ secrets.AZURE_FRONTEND_APP_NAME }}
        publish-profile: ${{ secrets.AZURE_WEBAPP_PUBLISH_PROFILE_FRONTEND }}
        images: ${{ secrets.AZURE_REGISTRY_URL }}/filevault-frontend:${{ github.sha }}
```

## Part 3: Local Development with Docker

### Docker Compose for Development
Create `docker-compose.dev.yml` for local development:

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: filevaultadmin
      POSTGRES_PASSWORD: localpassword
      POSTGRES_DB: filevault_db
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d

  backend:
    build: ./backend
    ports:
      - "8080:8080"
    environment:
      - PORT=8080
      - DATABASE_URL=postgresql://filevaultadmin:localpassword@postgres:5432/filevault_db?sslmode=disable
      - JWT_SECRET=local-development-secret
      - STORAGE_PATH=/app/storage
      - MAX_FILE_SIZE=10485760
      - RATE_LIMIT=10
      - STORAGE_QUOTA=104857600
      - CORS_ALLOWED_ORIGINS=http://localhost:3000
    volumes:
      - ./backend:/app
      - storage_data:/app/storage
    depends_on:
      - postgres

  frontend:
    build: ./frontend
    ports:
      - "3000:80"
    environment:
      - VITE_API_URL=http://localhost:8080/api/v1
      - VITE_MAX_FILE_SIZE=10485760
    volumes:
      - ./frontend/src:/app/src
    depends_on:
      - backend

volumes:
  postgres_data:
  storage_data:
```

### Development Commands

```bash
# Build and start all services
docker-compose -f docker-compose.dev.yml up --build

# Start services in background
docker-compose -f docker-compose.dev.yml up -d

# View logs
docker-compose -f docker-compose.dev.yml logs -f

# Stop all services
docker-compose -f docker-compose.dev.yml down

# Remove volumes (clean reset)
docker-compose -f docker-compose.dev.yml down -v

# Build specific service
docker-compose -f docker-compose.dev.yml build backend

# Execute commands in running container
docker-compose -f docker-compose.dev.yml exec backend sh
```

## Part 4: Production Dockerfile Optimizations

### Multi-stage Build Benefits
- **Smaller image size:** Only production artifacts are included
- **Security:** No build tools or source code in final image
- **Faster deployment:** Smaller images transfer faster

### Backend Production Optimizations

```dockerfile
# Enhanced backend Dockerfile with optimizations
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Create non-root user for final image
RUN adduser -D -g '' appuser

WORKDIR /app

# Copy dependency files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -a -installsuffix cgo -ldflags="-w -s" -o main .

# Final stage - minimal image
FROM scratch

# Copy CA certificates and user from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /etc/passwd /etc/passwd

# Copy binary
COPY --from=builder /app/main /main

# Use non-root user
USER appuser

EXPOSE 8080

ENTRYPOINT ["/main"]
```

### Frontend Production Optimizations

```dockerfile
# Enhanced frontend Dockerfile with optimizations
FROM node:18-alpine AS builder

WORKDIR /app

# Copy package files
COPY package*.json ./

# Install dependencies with optimizations
RUN npm ci --only=production --silent

# Copy source and build
COPY . .
RUN npm run build

# Production stage with optimized nginx
FROM nginx:alpine

# Remove default nginx config
RUN rm /etc/nginx/conf.d/default.conf

# Copy optimized nginx configuration
COPY nginx.conf /etc/nginx/conf.d/

# Copy built assets
COPY --from=builder /app/dist /usr/share/nginx/html

# Create non-root user
RUN addgroup -g 101 -S nginx
RUN adduser -S -D -H -u 101 -h /var/cache/nginx -s /sbin/nologin -G nginx -g nginx nginx

# Set proper permissions
RUN chown -R nginx:nginx /var/cache/nginx /var/run /var/log/nginx /usr/share/nginx/html

# Switch to non-root user
USER nginx

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
```

## Part 5: Container Security Best Practices

### Security Checklist

1. **Use specific image tags** (not `latest`)
2. **Run as non-root user**
3. **Multi-stage builds** to reduce attack surface
4. **Minimal base images** (Alpine, distroless)
5. **Regular security updates**
6. **Scan images for vulnerabilities**

### Environment Variables Management

```bash
# Use .env file for local development
echo "
DB_HOST=localhost
DB_USER=filevaultadmin
DB_PASSWORD=localpassword
DB_NAME=filevault_db
JWT_SECRET=local-development-secret
" > .env

# Load environment variables in docker-compose
docker-compose --env-file .env -f docker-compose.dev.yml up
```

## Part 6: Docker Commands Reference

### Building Images

```bash
# Build backend image
docker build -t filevault-backend ./backend

# Build frontend image
docker build -t filevault-frontend ./frontend

# Build with build arguments
docker build --build-arg VITE_API_URL=http://localhost:8080/api/v1 -t filevault-frontend ./frontend
```

### Running Containers

```bash
# Run backend container
docker run -p 8080:8080 --env-file .env filevault-backend

# Run frontend container
docker run -p 3000:80 filevault-frontend

# Run with volume mounts
docker run -v $(pwd)/storage:/app/storage -p 8080:8080 filevault-backend
```

### Container Management

```bash
# List running containers
docker ps

# View container logs
docker logs <container_id>

# Execute commands in container
docker exec -it <container_id> sh

# Stop container
docker stop <container_id>

# Remove container
docker rm <container_id>

# Remove image
docker rmi <image_name>
```

### Registry Operations

```bash
# Login to Azure Container Registry
docker login filevaultregistry.azurecr.io

# Tag image for registry
docker tag filevault-backend filevaultregistry.azurecr.io/filevault-backend:latest

# Push to registry
docker push filevaultregistry.azurecr.io/filevault-backend:latest

# Pull from registry
docker pull filevaultregistry.azurecr.io/filevault-backend:latest
```

## Part 7: Troubleshooting Docker Issues

### Common Problems and Solutions

**Container exits immediately:**
```bash
# Check logs for error messages
docker logs <container_id>

# Run container interactively
docker run -it <image_name> sh
```

**Port already in use:**
```bash
# Find process using port
lsof -i :8080

# Kill process
kill -9 <pid>

# Use different port mapping
docker run -p 8081:8080 <image_name>
```

**Build fails with dependency issues:**
```bash
# Clear Docker cache
docker builder prune -a

# Rebuild without cache
docker build --no-cache -t <image_name> .
```

**Container can't connect to database:**
```bash
# Check network connectivity
docker network ls
docker network inspect <network_name>

# Use host network for debugging
docker run --network host <image_name>
```

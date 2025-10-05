#!/bin/bash

echo "Setting up File Vault System..."

# Create necessary directories
mkdir -p backend/storage/files
mkdir -p docs/diagrams

# Copy environment files
cp .env.example .env
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env

# Install backend dependencies
echo "Installing backend dependencies..."
cd backend
go mod download
cd ..

# Install frontend dependencies
echo "Installing frontend dependencies..."
cd frontend
npm install
cd ..

# Setup database
echo "Setting up database..."
docker-compose up -d postgres
sleep 5
./scripts/migrate.sh

echo "Setup complete! Run 'make run' to start the application."
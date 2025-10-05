PROJECT_NAME=balkan-fv
COMPOSE_FILE=docker-compose.yml
COMPOSE_DEV_FILE=docker-compose.dev.yml
COMPOSE_PROD_FILE=docker-compose.prod.yml

.PHONY: help build run test clean

help:
	@echo "BalkanID File Vault - Docker Commands"
	@echo "======================================"
	@echo "  make build       - Build all Docker images"
	@echo "  make run         - Run the application"
	@echo "  make run-dev     - Run in development mode"
	@echo "  make run-prod    - Run in production mode"
	@echo "  make stop        - Stop all containers"
	@echo "  make clean       - Clean up containers and volumes"
	@echo "  make logs        - View container logs"
	@echo "  make test        - Run all tests"
	@echo "  make migrate     - Run database migrations"
	@echo "  make seed        - Seed the database"
	@echo "  make ps          - Show running containers"

build:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) build

run:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) up

run-dev:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_DEV_FILE) up

run-prod:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_PROD_FILE) up -d

stop:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) down

stop-dev:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_DEV_FILE) down

stop-prod:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_PROD_FILE) down

clean:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) down -v
	docker system prune -f
	rm -rf backend/storage/files/*

clean-all:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) down -v
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_DEV_FILE) down -v
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_PROD_FILE) down -v
	docker volume rm -f balkan_fv_postgres_data balkan_fv_redis_data balkan_fv_storage
	docker volume rm -f balkan_fv_postgres_dev_data balkan_fv_storage_dev
	docker volume rm -f balkan_fv_postgres_prod_data balkan_fv_redis_prod_data balkan_fv_storage_prod
	docker network rm -f balkan-fv-network balkan-fv-dev-network balkan-fv-prod-network

logs:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) logs -f

logs-backend:
	docker logs -f balkan-fv-backend

logs-frontend:
	docker logs -f balkan-fv-frontend

logs-db:
	docker logs -f balkan-fv-postgres

ps:
	docker-compose -p $(PROJECT_NAME) -f $(COMPOSE_FILE) ps

test:
	cd backend && go test ./...
	cd frontend && npm test

migrate:
	docker exec -it balkan-fv-postgres psql -U postgres -d balkan_filevault -f /docker-entrypoint-initdb.d/001_initial_schema.sql

seed:
	./scripts/seed.sh

# Individual service commands
backend-shell:
	docker exec -it balkan-fv-backend /bin/sh

frontend-shell:
	docker exec -it balkan-fv-frontend /bin/sh

db-shell:
	docker exec -it balkan-fv-postgres psql -U postgres -d balkan_filevault

redis-cli:
	docker exec -it balkan-fv-redis redis-cli
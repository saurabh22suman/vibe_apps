.PHONY: help build up down logs clean install-deps dev-backend dev-frontend

# Default target
help:
	@echo "Vibe Apps Development Commands"
	@echo "=============================="
	@echo "build          - Build all Docker images"
	@echo "up             - Start all services with Docker Compose"
	@echo "down           - Stop all services"
	@echo "logs           - View logs from all services"
	@echo "clean          - Remove containers, volumes, and images"
	@echo "install-deps   - Install all dependencies locally"
	@echo "dev-backend    - Run backend in development mode"
	@echo "dev-frontend   - Run frontend in development mode"
	@echo "sqlc-generate  - Generate SQLC code"

# Docker commands
build:
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

clean:
	docker-compose down -v --rmi all --remove-orphans

# Development commands
install-deps:
	cd backend && go mod tidy
	cd frontend && npm install

dev-backend:
	cd backend && go run main.go

dev-frontend:
	cd frontend && npm run dev

sqlc-generate:
	cd backend && sqlc generate

# Database commands
db-setup:
	docker run --name vibe_apps_db_dev \
		-e POSTGRES_DB=vibe_apps \
		-e POSTGRES_USER=postgres \
		-e POSTGRES_PASSWORD=password \
		-p 5432:5432 \
		-d postgres:15-alpine

db-migrate:
	PGPASSWORD=password psql -h localhost -U postgres -d vibe_apps -f database/init.sql

db-reset:
	docker stop vibe_apps_db_dev || true
	docker rm vibe_apps_db_dev || true
	$(MAKE) db-setup
	sleep 5
	$(MAKE) db-migrate

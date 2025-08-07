.PHONY: help build up down logs clean test lint frontend-test backend-test seed

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build all Docker images"
	@echo "  up           - Start all services"
	@echo "  down         - Stop all services"
	@echo "  logs         - Show logs from all services"
	@echo "  clean        - Remove all containers and volumes"
	@echo "  test         - Run all tests"
	@echo "  lint         - Run linting for all services"
	@echo "  frontend-test - Run frontend tests only"
	@echo "  backend-test  - Run backend tests only"
	@echo "  seed         - Seed database with test data"

# Build all images
build:
	docker-compose build

# Start all services
up:
	docker-compose up -d
	@echo "Services starting up..."
	@echo "Frontend: http://localhost:3000"
	@echo "Backend API: http://localhost:8080"
	@echo "Mock Salesforce: http://localhost:8081"
	@echo "Mock Zendesk: http://localhost:8082"
	@echo "Mock Analytics: http://localhost:8083"

# Start services with logs
up-logs:
	docker-compose up

# Stop all services
down:
	docker-compose down

# Show logs
logs:
	docker-compose logs -f

# Clean everything
clean:
	docker-compose down -v --remove-orphans
	docker system prune -f

# Run all tests
test: backend-test frontend-test

# Run backend tests
backend-test:
	cd backend && go test ./...

# Run frontend tests
frontend-test:
	cd frontend && npm test

# Lint all code
lint:
	cd backend && go fmt ./...
	cd backend && go vet ./...
	cd frontend && npm run lint

# Seed database
seed:
	docker-compose exec postgres psql -U reach -d reach_cx -f /docker-entrypoint-initdb.d/seed-data.sql

# Development helpers
dev-backend:
	cd backend && go run cmd/api/main.go

dev-frontend:
	cd frontend && npm start

# Database helpers
db-migrate:
	docker-compose exec backend go run migrations/migrate.go up

db-reset:
	docker-compose exec postgres psql -U reach -d reach_cx -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
	make db-migrate
	make seed
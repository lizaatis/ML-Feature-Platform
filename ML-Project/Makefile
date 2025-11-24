.PHONY: help build test clean up down logs restart

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all services
	@echo "Building all services..."
	docker-compose build

up: ## Start all services
	@echo "Starting all services..."
	docker-compose up -d
	@echo "Services started. Waiting for initialization..."
	@sleep 5
	@echo "Services are ready!"
	@echo "API: http://localhost:8080"
	@echo "Prometheus: http://localhost:9090"
	@echo "Grafana: http://localhost:3000"

down: ## Stop all services
	@echo "Stopping all services..."
	docker-compose down

restart: ## Restart all services
	@echo "Restarting all services..."
	docker-compose restart

logs: ## Show logs from all services
	docker-compose logs -f

logs-producer: ## Show producer logs
	docker-compose logs -f producer

logs-aggregator: ## Show aggregator logs
	docker-compose logs -f aggregator

logs-api: ## Show API logs
	docker-compose logs -f api

test: ## Run tests
	@echo "Running tests..."
	go test ./pkg/features/... -v

test-all: ## Run all tests
	@echo "Running all tests..."
	go test ./... -v

clean: ## Clean up containers and volumes
	@echo "Cleaning up..."
	docker-compose down -v
	docker system prune -f

install-deps: ## Install Go dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

fmt: ## Format Go code
	@echo "Formatting code..."
	go fmt ./...

lint: ## Run linter
	@echo "Running linter..."
	@if command -v golangci-lint > /dev/null; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install it from https://golangci-lint.run/"; \
	fi

check: fmt test ## Format code and run tests

status: ## Show service status
	@echo "Service Status:"
	@docker-compose ps


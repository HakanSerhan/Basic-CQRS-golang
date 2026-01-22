.PHONY: all build test clean docker-up docker-down migrate lint help

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt

# Services
SERVICES=user-service product-service inventory-service cart-service order-service payment-service shipping-service notification-service api-gateway

# Docker
DOCKER_COMPOSE=docker-compose

help: ## Display this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

all: build ## Build all services

build: ## Build all services
	@for service in $(SERVICES); do \
		echo "Building $$service..."; \
		cd services/$$service && $(GOBUILD) -o bin/$$service ./cmd/main.go && cd ../..; \
	done

build-service: ## Build a specific service (usage: make build-service SERVICE=user-service)
	@echo "Building $(SERVICE)..."
	@cd services/$(SERVICE) && $(GOBUILD) -o bin/$(SERVICE) ./cmd/main.go

test: ## Run tests for all services
	@for service in $(SERVICES); do \
		echo "Testing $$service..."; \
		cd services/$$service && $(GOTEST) -v ./... && cd ../..; \
	done

test-service: ## Test a specific service (usage: make test-service SERVICE=user-service)
	@echo "Testing $(SERVICE)..."
	@cd services/$(SERVICE) && $(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@for service in $(SERVICES); do \
		echo "Testing $$service with coverage..."; \
		cd services/$$service && $(GOTEST) -coverprofile=coverage.out ./... && cd ../..; \
	done

lint: ## Run linter
	@golangci-lint run ./...

fmt: ## Format code
	@$(GOFMT) -s -w .

tidy: ## Tidy all modules
	@cd pkg && $(GOMOD) tidy
	@for service in $(SERVICES); do \
		cd services/$$service && $(GOMOD) tidy && cd ../..; \
	done

docker-up: ## Start all infrastructure services
	@$(DOCKER_COMPOSE) up -d

docker-down: ## Stop all infrastructure services
	@$(DOCKER_COMPOSE) down

docker-logs: ## View logs from infrastructure services
	@$(DOCKER_COMPOSE) logs -f

docker-clean: ## Remove all containers and volumes
	@$(DOCKER_COMPOSE) down -v --remove-orphans

migrate-up: ## Run database migrations
	@./scripts/migrate.sh up

migrate-down: ## Rollback database migrations
	@./scripts/migrate.sh down

seed: ## Seed the database with sample data
	@./scripts/seed.sh

run-user-service: ## Run user service locally
	@cd services/user-service && $(GOCMD) run ./cmd/main.go

run-product-service: ## Run product service locally
	@cd services/product-service && $(GOCMD) run ./cmd/main.go

run-api-gateway: ## Run API gateway locally
	@cd api-gateway && $(GOCMD) run ./cmd/main.go

clean: ## Clean build artifacts
	@for service in $(SERVICES); do \
		rm -rf services/$$service/bin; \
	done

proto: ## Generate protobuf files
	@./scripts/generate-proto.sh

dev: docker-up ## Start development environment
	@echo "Development environment started!"
	@echo "PostgreSQL: localhost:5432"
	@echo "MongoDB: localhost:27017"
	@echo "RabbitMQ: localhost:5672 (Management: localhost:15672)"
	@echo "Redis: localhost:6379"
	@echo "Jaeger: localhost:16686"



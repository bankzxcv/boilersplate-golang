.PHONY: help build run test clean docker-up docker-down deps migrate fmt vet lint

# Variables
APP_NAME=boilerplate-api
MAIN_PATH=./cmd/api
BUILD_DIR=./bin
DOCKER_COMPOSE=docker-compose

# Colors for terminal output
GREEN := \033[0;32m
NC := \033[0m # No Color

help: ## Display this help screen
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

deps: ## Download dependencies
	@echo "$(GREEN)Downloading dependencies...$(NC)"
	go mod download
	go mod tidy

build: ## Build the application
	@echo "$(GREEN)Building application...$(NC)"
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(GREEN)Build complete: $(BUILD_DIR)/$(APP_NAME)$(NC)"

run: ## Run the application
	@echo "$(GREEN)Running application...$(NC)"
	go run $(MAIN_PATH)/main.go

run-mongodb: ## Run with MongoDB (requires Docker Compose)
	@echo "$(GREEN)Running with MongoDB...$(NC)"
	APP_DATABASE_DRIVER=mongodb go run $(MAIN_PATH)/main.go

run-postgres: ## Run with PostgreSQL (requires Docker Compose)
	@echo "$(GREEN)Running with PostgreSQL...$(NC)"
	APP_DATABASE_DRIVER=postgres \
	APP_DATABASE_HOST=localhost \
	APP_DATABASE_PORT=5432 \
	APP_DATABASE_USERNAME=postgres \
	APP_DATABASE_PASSWORD=password \
	go run $(MAIN_PATH)/main.go

run-mysql: ## Run with MySQL (requires Docker Compose)
	@echo "$(GREEN)Running with MySQL...$(NC)"
	APP_DATABASE_DRIVER=mysql \
	APP_DATABASE_HOST=localhost \
	APP_DATABASE_PORT=3306 \
	APP_DATABASE_USERNAME=user \
	APP_DATABASE_PASSWORD=password \
	go run $(MAIN_PATH)/main.go

test: ## Run tests
	@echo "$(GREEN)Running tests...$(NC)"
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-short: ## Run short tests
	@echo "$(GREEN)Running short tests...$(NC)"
	go test -short -v ./...

fmt: ## Format code
	@echo "$(GREEN)Formatting code...$(NC)"
	go fmt ./...

vet: ## Run go vet
	@echo "$(GREEN)Running go vet...$(NC)"
	go vet ./...

lint: ## Run golangci-lint (requires golangci-lint to be installed)
	@echo "$(GREEN)Running linter...$(NC)"
	golangci-lint run

clean: ## Clean build artifacts
	@echo "$(GREEN)Cleaning...$(NC)"
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean

docker-up: ## Start Docker Compose services
	@echo "$(GREEN)Starting Docker services...$(NC)"
	$(DOCKER_COMPOSE) up -d
	@echo "$(GREEN)Docker services started$(NC)"

docker-down: ## Stop Docker Compose services
	@echo "$(GREEN)Stopping Docker services...$(NC)"
	$(DOCKER_COMPOSE) down
	@echo "$(GREEN)Docker services stopped$(NC)"

docker-logs: ## View Docker Compose logs
	$(DOCKER_COMPOSE) logs -f

docker-clean: ## Remove Docker volumes
	@echo "$(GREEN)Removing Docker volumes...$(NC)"
	$(DOCKER_COMPOSE) down -v
	@echo "$(GREEN)Docker volumes removed$(NC)"

db-mongodb: ## Start only MongoDB
	@echo "$(GREEN)Starting MongoDB...$(NC)"
	$(DOCKER_COMPOSE) up -d mongodb

db-postgres: ## Start only PostgreSQL
	@echo "$(GREEN)Starting PostgreSQL...$(NC)"
	$(DOCKER_COMPOSE) up -d postgres

db-mysql: ## Start only MySQL
	@echo "$(GREEN)Starting MySQL...$(NC)"
	$(DOCKER_COMPOSE) up -d mysql

# Development workflow
dev-mongodb: docker-up run-mongodb ## Start MongoDB and run app

dev-postgres: db-postgres run-postgres ## Start PostgreSQL and run app

dev-mysql: db-mysql run-mysql ## Start MySQL and run app

# Check if go.sum is up to date
verify: ## Verify dependencies
	@echo "$(GREEN)Verifying dependencies...$(NC)"
	go mod verify

# Update all dependencies
update-deps: ## Update all dependencies
	@echo "$(GREEN)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy

# Show current configuration
show-config: ## Show current configuration
	@echo "$(GREEN)Current configuration:$(NC)"
	@cat config/config.yaml

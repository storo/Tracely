.PHONY: all build test test-unit test-int test-cover test-bench lint mocks clean dev help frontend frontend-dev

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=tracely
BINARY_PATH=./cmd/server

# Build flags
LDFLAGS=-ldflags "-s -w"

all: lint test build ## Run lint, test, and build

build: ## Build the binary
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) $(BINARY_PATH)

dev: ## Run with hot reload (requires air)
	air

run: build ## Build and run
	./$(BINARY_NAME)

# Testing
test: ## Run all tests
	$(GOTEST) ./... -v -race

test-unit: ## Run unit tests only (domain, service)
	$(GOTEST) ./internal/domain/... ./internal/service/... -v

test-int: ## Run integration tests
	$(GOTEST) ./internal/repository/... -v -tags=integration

test-cover: ## Run tests with coverage
	$(GOTEST) ./... -coverprofile=coverage.out -covermode=atomic
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-bench: ## Run benchmark tests
	$(GOTEST) ./internal/ingestion/... -bench=. -benchmem

test-watch: ## Run tests in watch mode (requires gotestsum)
	gotestsum --watch

# Code quality
lint: ## Run linter
	golangci-lint run ./...

fmt: ## Format code
	$(GOCMD) fmt ./...
	goimports -w .

vet: ## Run go vet
	$(GOCMD) vet ./...

# Mocks
mocks: ## Generate mocks
	@echo "Generating mocks..."
	mockgen -source=internal/repository/interfaces.go -destination=test/mocks/repository_mock.go -package=mocks
	mockgen -source=internal/service/interfaces.go -destination=test/mocks/service_mock.go -package=mocks 2>/dev/null || true

# Dependencies
deps: ## Download dependencies
	$(GOMOD) download
	$(GOMOD) tidy

deps-update: ## Update dependencies
	$(GOMOD) get -u ./...
	$(GOMOD) tidy

# Tools
tools: ## Install development tools
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install go.uber.org/mock/mockgen@latest
	go install github.com/air-verse/air@latest
	go install gotest.tools/gotestsum@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Database
migrate: ## Run migrations
	@echo "Running migrations..."
	$(GOCMD) run ./cmd/migrate up

migrate-down: ## Rollback last migration
	@echo "Rolling back migration..."
	$(GOCMD) run ./cmd/migrate down

# Frontend
frontend: ## Build frontend for production
	cd web && npm install && npm run build
	rm -rf internal/web/static
	cp -r web/out internal/web/static

frontend-dev: ## Run frontend dev server
	cd web && npm run dev

# Docker
docker-build: frontend ## Build Docker image (includes frontend)
	docker build -t tracely:latest .

docker-run: ## Run in Docker
	docker run -p 8080:8080 tracely:latest

# Cleanup
clean: ## Clean build artifacts
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf tmp/

# Help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help

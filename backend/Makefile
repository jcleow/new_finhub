.PHONY: help build test lint fmt vet clean run dev

help: ## Show this help
	@egrep -h '\s##\s' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/cpf-engine main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run golangci-lint
	golangci-lint run

fmt: ## Format Go code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

clean: ## Clean build artifacts
	rm -rf bin/ coverage.out coverage.html

run: ## Run the application
	go run main.go

dev: ## Run in development mode with hot reload (requires air)
	air

deps: ## Install dependencies
	go mod tidy
	go mod download

install-tools: ## Install development tools
	go install github.com/cosmtrek/air@latest

security: ## Run security scan
	gosec ./...

all: fmt vet lint test build ## Run all quality checks and build
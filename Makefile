.PHONY: help lint fmt vet build test clean docker-up docker-down run migrate-check migrate-up

# Default target
help:
	@echo "Available targets:"
	@echo "  make lint           - Run golangci-lint"
	@echo "  make fmt            - Format Go code"
	@echo "  make vet            - Run go vet"
	@echo "  make build          - Build the application"
	@echo "  make test           - Run tests"
	@echo "  make test-coverage  - Run tests with coverage"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make docker-up      - Start Docker services"
	@echo "  make docker-down    - Stop Docker services"
	@echo "  make run            - Run the application"
	@echo "  make migrate-check  - Check migration status without applying"
	@echo "  make migrate-up     - Run pending database migrations"
	@echo "  make ci             - Run all CI checks (lint, vet, test, build)"

# Linting
lint:
	@echo "Running golangci-lint..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found. Install it from https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run --timeout=5m

# Formatting
fmt:
	@echo "Formatting Go code..."
	go fmt ./...

# Go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Build
build:
	@echo "Building application..."
	go build -o ./bin/server ./cmd/server

# Tests
test:
	@echo "Running tests..."
	go test -v -race ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf ./bin ./tmp ./coverage.out ./coverage.html

# Docker
docker-up:
	@echo "Starting Docker services..."
	docker compose up -d postgres redis rabbitmq

docker-down:
	@echo "Stopping Docker services..."
	docker compose down

# Run application
run: docker-up
	@echo "Running application..."
	go run ./cmd/server

# Database migrations
migrate-check:
	@echo "Checking migration status..."
	go run ./cmd/migrate -check

migrate-up: docker-up
	@echo "Running database migrations..."
	go run ./cmd/migrate

# CI - Run all checks
ci: fmt vet lint test build
	@echo "All CI checks passed!"

# Install development tools
install-tools:
	@echo "Installing development tools..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin)
	@echo "Tools installed successfully!"

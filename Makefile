.PHONY: swagger dev run test tidy build

# Variables
APP_NAME = task-management
AIR_CMD = $(shell command -v air 2>/dev/null || echo "")

# Generate Swagger documentation
swagger:
	@echo "==> Generating Swagger documentation..."
	PATH="$$PATH:$$(go env GOPATH)/bin" swag init -g cmd/api/main.go -o docs
	@echo "==> Swagger docs generated at ./docs/"

# Run with hot reload (requires air)
dev: check-air
	@echo "==> Starting $(APP_NAME) with hot reload..."
	air

# Run without hot reload
run:
	@echo "==> Starting $(APP_NAME)..."
	go run cmd/api/main.go

# Run unit tests
test:
	@echo "==> Running tests..."
	go test ./... -v

# Tidy dependencies
tidy:
	go mod tidy

# Build binary
build:
	@echo "==> Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) cmd/api/main.go
	@echo "==> Binary built at ./bin/$(APP_NAME)"

# Check if air is installed
check-air:
ifndef AIR_CMD
	@echo "air is not installed. Installing..."
	go install github.com/air-verse/air@latest
endif

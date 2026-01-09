.PHONY: run build test clean help

# Variables
BINARY_NAME=restaurant-ordering-system
MAIN_PATH=./cmd/server/main.go

# Default target
help:
	@echo "Available targets:"
	@echo "  run       - Run the application"
	@echo "  build     - Build the application binary"
	@echo "  test      - Run tests"
	@echo "  clean     - Remove binary files"
	@echo "  deps      - Download dependencies"
	@echo "  help      - Show this help message"

# Run the application
run:
	@echo "Starting application..."
	go run $(MAIN_PATH)

# Build the application
build:
	@echo "Building application..."
	go build -o bin/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: bin/$(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@echo "Clean complete"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run

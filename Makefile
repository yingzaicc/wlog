.PHONY: all build test clean fmt lint run-examples

# Variables
BINARY_NAME=wlog
BUILD_DIR=build
GO=go

# Default target
all: build

# Build all packages
build:
	@echo "Building all packages..."
	$(GO) build ./...

# Run tests
test:
	@echo "Running tests..."
	$(GO) test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GO) clean
	rm -f $(BUILD_DIR)/*
	rm -f *.log

# Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run

# Run basic example
run-basic:
	@echo "Running basic example..."
	$(GO) run examples/basic/main.go

# Run advanced example
run-advanced:
	@echo "Running advanced example..."
	$(GO) run examples/advanced/main.go

# Run all examples
run-examples: run-basic run-advanced

# Install dependencies
deps:
	@echo "Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy

# Display help
help:
	@echo "Available targets:"
	@echo "  all           - Build all packages (default)"
	@echo "  build         - Build all packages"
	@echo "  test          - Run tests"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format code"
	@echo "  lint          - Run linter"
	@echo "  run-basic     - Run basic example"
	@echo "  run-advanced  - Run advanced example"
	@echo "  run-examples  - Run all examples"
	@echo "  deps          - Install dependencies"
	@echo "  help          - Display this help message"

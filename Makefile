.PHONY: build install clean test lint run dev

# Binary name
BINARY_NAME=yt
BUILD_DIR=build
CMD_DIR=cmd/yt

# Version from git tag or default
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.version=$(VERSION)"

# Build for current platform
build:
	@echo "Building $(BINARY_NAME) v$(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	@go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Built: $(BUILD_DIR)/$(BINARY_NAME)"

# Build for multiple platforms
build-all:
	@echo "Building $(BINARY_NAME) v$(VERSION) for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	
	# Linux
	@GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./$(CMD_DIR)
	@GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./$(CMD_DIR)
	
	# macOS
	@GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./$(CMD_DIR)
	@GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./$(CMD_DIR)
	
	# Windows
	@GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./$(CMD_DIR)
	
	@echo "Built binaries in $(BUILD_DIR)/"

# Install to GOPATH/bin
install: build
	@echo "Installing $(BINARY_NAME)..."
	@go install $(LDFLAGS) ./$(CMD_DIR)
	@echo "Installed: $(shell go env GOPATH)/bin/$(BINARY_NAME)"

# Install to /usr/local/bin (requires sudo)
install-global: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@sudo chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "Installed: /usr/local/bin/$(BINARY_NAME)"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Lint code
lint:
	@echo "Running linters..."
	@go vet ./...
	@go fmt ./...
	@golangci-lint run 2>/dev/null || echo "golangci-lint not installed, skipping advanced linting"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@go clean

# Run directly (development)
run:
	@go run ./$(CMD_DIR) $(ARGS)

# Development mode with hot reload (if air is installed)
dev:
	@if command -v air >/dev/null 2>&1; then \\
		air -c .air.toml; \\
	else \\
		echo "air not installed. Install with: go install github.com/air-verse/air@latest"; \\
		echo "Running normally..."; \\
		go run ./$(CMD_DIR) $(ARGS); \\
	fi

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build binary for current platform"
	@echo "  build-all    - Build binaries for all platforms"
	@echo "  install      - Install to GOPATH/bin"
	@echo "  install-global - Install to /usr/local/bin (requires sudo)"
	@echo "  test         - Run tests"
	@echo "  lint         - Run linters and formatters"
	@echo "  clean        - Clean build artifacts"
	@echo "  run          - Run directly (use ARGS='...' for arguments)"
	@echo "  dev          - Development mode with hot reload"
	@echo "  help         - Show this help"
	@echo ""
	@echo "Examples:"
	@echo "  make run ARGS='auth login'"
	@echo "  make run ARGS='channel info --json'"
	@echo "  make install"
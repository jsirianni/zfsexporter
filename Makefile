# ZFS Exporter Makefile

# Variables
BINARY_NAME=zfsexporter
MAIN_PATH=./cmd/exporter
BUILD_DIR=./bin

# Default target
.PHONY: all
all: build

# Build the main program
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

# Test all packages
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...

# Lint with revive
.PHONY: lint
lint:
	@echo "Running revive linter..."
	go tool github.com/mgechev/revive -config revive.toml ./...

# Security scan with gosec
.PHONY: gosec
gosec:
	@echo "Running gosec security scanner..."
	go tool github.com/securecodewarrior/gosec/v2/cmd/gosec ./...

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	go clean

# Install tools
.PHONY: install-tools
install-tools:
	go get -tool github.com/mgechev/revive@latest
	go get -tool github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

# Run all checks
.PHONY: check
check: test lint gosec

# Help target
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build        - Build the main program"
	@echo "  test         - Run all tests"
	@echo "  lint         - Run revive linter"
	@echo "  gosec        - Run gosec security scanner"
	@echo "  clean        - Clean build artifacts"
	@echo "  install-tools- Install development tools"
	@echo "  check        - Run all checks (test, lint, gosec)"
	@echo "  help         - Show this help message"

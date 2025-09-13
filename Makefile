# Include .env file if it exists
-include .env

.PHONY: run-http

# Go parameters
BINARY_NAME=bez-atlas
MAIN_FILE= cmd/http-server/main.go

# Tools
SWAG=swag

# Default command
all: clean swagger mock test run

# Run the application
run-http:
	@echo "Running service..."
	cd cmd/http-server && go run .

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger documentation..."
	$(SWAG) init -g $(MAIN_FILE) -o docs


# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f $(BINARY_NAME)
	rm -rf docs
	go clean

# Build the application
build:
	@echo "Building application..."
	go build -o $(BINARY_NAME) $(MAIN_FILE)


# Help command
help:
	@echo "Available commands:"
	@echo "  make run-http                    - Run the application"
	@echo "  make deps                   - Install dependencies"
	@echo "  make clean                  - Clean build artifacts"
	@echo "  make build                  - Build the application"
	@echo "  make all                    - Run clean, swagger and run"

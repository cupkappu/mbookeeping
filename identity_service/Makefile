# Identity Service Makefile

.PHONY: build run test test-e2e migrate clean deps proto

# Build the server
build:
	go build -o server ./cmd/server

# Run the server
run: build
	./server

# Run with custom config
run-config:
	CONFIG_PATH=$(CONFIG_PATH) ./server

# Download dependencies
deps:
	go mod download
	go mod tidy

# Run database migrations
migrate:
	go run ./cmd/migrate/main.go -config configs/config.yaml

# Run unit tests
test:
	go test ./... -v -short -cover

# Run all tests
test-all:
	go test ./... -v -cover

# Clean build artifacts
clean:
	rm -f server
	go clean -cache

# Show help
help:
	@echo "Identity Service Makefile targets:"
	@echo ""
	@echo "  build       - Build the server binary"
	@echo "  run         - Build and run the server"
	@echo "  run-config  - Run with custom config path (CONFIG_PATH=...)"
	@echo "  deps        - Download and tidy dependencies"
	@echo "  migrate     - Run database migrations"
	@echo "  test        - Run unit tests (short mode)"
	@echo "  test-all    - Run all tests with coverage"
	@echo "  clean       - Clean build artifacts"
	@echo "  help        - Show this help message"

# Rate Service Makefile

.PHONY: build run test test-integration test-e2e test-e2e-rest test-e2e-grpc test-e2e-all test-e2e-graph test-e2e-cache clean deps proto

UNIT_TEST_PACKAGES := $(shell go list ./... | grep -v '/tests/e2e')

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

# Generate proto files
proto:
	protoc --go_out=. --go-grpc_out=. api/proto/rate.proto

# Run unit tests (if any)
test:
	go test $(UNIT_TEST_PACKAGES) -v -short

test-integration:
	go test $(UNIT_TEST_PACKAGES) -v

# Run all E2E tests
test-e2e: ## Run all E2E tests
	go test -v ./tests/e2e/...

# Run REST API E2E tests
test-e2e-rest: ## Run REST API E2E tests
	go test -v ./tests/e2e/... -run TestREST

# Run gRPC API E2E tests
test-e2e-grpc: ## Run gRPC API E2E tests
	go test -v ./tests/e2e/... -run TestGRPC

# Run graph path E2E tests
test-e2e-graph: ## Run graph path E2E tests
	go test -v ./tests/e2e/... -run TestGraph

# Run cache E2E tests
test-e2e-cache: ## Run cache E2E tests
	go test -v ./tests/e2e/... -run TestCache

# Run complete E2E test suite (starts server, runs tests, stops server)
test-e2e-all: ## Run complete E2E test suite with server lifecycle
	@echo "Starting Rate Service..."
	CONFIG_PATH=./configs/config.yaml go run ./cmd/server &
	SERVICE_PID=$$!
	sleep 3
	@echo "Running E2E tests..."
	go test -v ./tests/e2e/...
	TEST_EXIT=$$?
	@echo "Stopping Rate Service..."
	kill $$SERVICE_PID 2>/dev/null || true
	wait $$SERVICE_PID 2>/dev/null || true
	exit $$TEST_EXIT

# Run E2E tests against already running server
test-e2e-running: ## Run E2E tests against running server (server must be started separately)
	@echo "Running E2E tests against running server..."
	go test -v ./tests/e2e/...

# Clean build artifacts
clean:
	rm -f server
	go clean -cache

# Show help
help:
	@echo "Rate Service Makefile targets:"
	@echo ""
	@echo "  build       - Build the server binary"
	@echo "  run         - Build and run the server"
	@echo "  run-config  - Run with custom config path (CONFIG_PATH=...)"
	@echo "  deps        - Download and tidy dependencies"
	@echo "  proto       - Generate Go code from proto files"
	@echo "  test        - Run unit tests (short mode)"
	@echo "  test-e2e    - Run all E2E tests"
	@echo "  test-e2e-rest   - Run REST API E2E tests"
	@echo "  test-e2e-grpc   - Run gRPC API E2E tests"
	@echo "  test-e2e-graph  - Run graph path E2E tests"
	@echo "  test-e2e-cache  - Run cache E2E tests"
	@echo "  test-e2e-all - Run complete E2E suite with server lifecycle"
	@echo "  test-e2e-running - Run tests against already running server"
	@echo "  clean       - Clean build artifacts"
	@echo "  help        - Show this help message"

lint:
	golangci-lint run ./...

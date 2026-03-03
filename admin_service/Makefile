# Admin Service Makefile

.PHONY: build run test test-integration test-e2e migrate clean deps proto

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

test-integration:
	go test ./... -v -cover

# Run E2E tests (requires server running on localhost:8080 and :50056)
test-e2e:
	go test -tags=e2e ./tests/e2e/... -v

# Run all tests
test-all:
	go test ./... -v -cover

# Clean build artifacts
clean:
	rm -f server
	go clean -cache

# Generate gRPC code from proto files
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		-I api/proto api/proto/admin/admin.proto

# Show help
help:
	@echo "Admin Service Makefile targets:"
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

lint:
	golangci-lint run ./...

.PHONY: run test test-integration test-e2e build lint init

# Build binary
build:
	go build -o bin/server ./cmd/server

# Run development server
run: build
	./bin/server

# Run tests
test:
	go test ./... -v -cover

test-integration:
	go test ./... -v -cover

# Run E2E tests (requires PostgreSQL)
test-e2e:
	DB_HOST=localhost DB_PORT=5433 go test ./tests/e2e/... -v

# Run linter
lint:
	golangci-lint run ./...

# Initialize dependencies and tools
init:
	go mod download
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

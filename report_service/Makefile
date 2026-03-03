.PHONY: test test-integration test-e2e run run-test-server

test:
	go test ./... -v -short

test-integration:
	go test ./... -v

# Run E2E tests (requires server running on localhost:8086)
test-e2e:
	go test -tags=e2e ./tests/e2e/... -v

run:
	go run ./cmd/server/main.go

run-test-server:
	CONFIG_PATH=configs/config.yaml go run ./cmd/server/main.go

lint:
	golangci-lint run ./...

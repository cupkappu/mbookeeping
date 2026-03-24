.PHONY: init deps test test-integration lint run build migrate e2e test-e2e run-test-server

UNIT_TEST_PACKAGES := $(shell go list ./... | grep -v '/tests/e2e' | grep -v '/tests/integration')

init:
	go mod tidy
	go install github.com/99designs/gqlgen@latest
	go install github.com/presslabs/controller-util/cmd/schemapasta@latest

deps:
	go mod tidy
	go get github.com/99designs/gqlgen@latest

test:
	APP_PORT=8081 CLICKHOUSE_HOST=localhost CLICKHOUSE_PASSWORD=test go test $(UNIT_TEST_PACKAGES) -v -cover -short

test-integration:
	APP_PORT=8081 CLICKHOUSE_HOST=localhost CLICKHOUSE_PASSWORD=test go test ./tests/integration/... -v -cover

lint:
	golangci-lint run ./...

run:
	go run ./cmd/server/main.go

build:
	go build -o bin/server ./cmd/server

migrate:
	go run ./cmd/migrate/main.go -config configs/config.yaml

# E2E Test Commands
e2e: test-e2e

test-e2e:
	@echo "Running E2E tests..."
	@clickhouse-client --query "CREATE DATABASE IF NOT EXISTS journal_service_test" 2>/dev/null || true
	APP_PORT=8081 CLICKHOUSE_HOST=localhost CLICKHOUSE_PASSWORD=test go test -tags e2e ./tests/e2e/... -v -cover

run-test-server:
	@echo "Starting test server..."
	CONFIG_PATH=configs/config_test.yaml go run ./cmd/server/main.go

run-e2e: run-test-server
	@echo "E2E tests require a running server. Start with: make run-test-server"
	@echo "Then run: go test ./tests/e2e/... -v"

.PHONY: run test test-integration build docker-up docker-down clean

run: build
	@echo "Starting social_service..."
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test ./... -v -cover

test-integration:
	go test ./... -v -cover

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

docker-up:
	docker-compose -f docker-compose.dev.yaml up -d

docker-down:
	docker-compose -f docker-compose.dev.yaml down

clean:
	rm -rf bin/

lint:
	golangci-lint run ./...

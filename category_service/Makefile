.PHONY: test run run-test-server

test:
	go test ./... -v -short

run:
	go run ./cmd/server/main.go -config config.yaml

run-test-server:
	CONFIG_PATH=config.yaml go run ./cmd/server/main.go

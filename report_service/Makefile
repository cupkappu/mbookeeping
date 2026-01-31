.PHONY: test run run-test-server

test:
	go test ./... -v -short

run:
	go run ./cmd/server/main.go

run-test-server:
	CONFIG_PATH=configs/config.yaml go run ./cmd/server/main.go

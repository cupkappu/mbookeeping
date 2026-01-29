# Rate Service

A microservice for managing and aggregating exchange rates.

## Architecture

- **cmd/server**: Application entrypoint
- **configs**: Configuration management
- **internal/api**: API layer (REST/gRPC)
- **internal/cache**: Redis caching
- **internal/graph**: Path finding for currency conversion
- **internal/provider**: Exchange rate providers (static, exchange, aggregator)
- **internal/service**: Business logic layer
- **api/proto**: Protocol Buffer definitions

## Configuration

See `configs/config.yaml` for configuration options.

## Building

```bash
go build ./cmd/server
```

## Running

```bash
./server
```

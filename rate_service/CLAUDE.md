# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Rate Service is a Go microservice for managing and aggregating cryptocurrency exchange rates. It provides both REST (chi/v5) and gRPC APIs for querying exchange rates, performing currency conversions, and finding optimal conversion paths through graph-based path finding.

## Commands

```bash
# Build the server
go build ./cmd/server

# Run the server
go run ./cmd/server
# Or with custom config path:
CONFIG_PATH=/path/to/config.yaml ./server

# Manage dependencies
go mod download
go mod tidy
```

## Architecture

The service follows a clean layered architecture:

```
Entry Point (cmd/server)
    │
    ├── API Layer (internal/api)
    │   ├── REST (chi/v5): /health, /v1/rate/*, /v1/convert
    │   └── gRPC: GetRate, GetRateBatch, Convert
    │
    ├── Service Layer (internal/service)
    │   ├── Rate caching with Redis
    │   ├── Provider registry
    │   └── Graph-based path finding for indirect conversions
    │
    ├── Provider Layer (internal/provider)
    │   ├── Static Provider: Hardcoded rates
    │   ├── Exchange Provider: External API calls
    │   └── Aggregator Provider: Combines multiple providers
    │
    └── Cache Layer (internal/cache)
        └── Redis caching with key prefixing
```

## Key Patterns

1. **Provider Interface Pattern**: All rate sources implement the `Provider` interface in `internal/provider/interface.go`, allowing pluggable data sources.

2. **Graph-Based Path Finding**: Uses Dijkstra's algorithm with `-log(rate)` weights in `internal/graph/path.go` to find optimal conversion paths when direct pairs don't exist.

3. **Configurable Providers**: Providers are registered from `configs/config.yaml`, allowing runtime configuration without code changes.

## Key Files

| File | Purpose |
|------|---------|
| `cmd/server/main.go` | Application entrypoint, initializes Redis, service, and servers |
| `internal/service/rate.go` | Core business logic, rate lookups, conversions, caching |
| `internal/graph/path.go` | Dijkstra's algorithm for best conversion paths |
| `internal/provider/aggregator.go` | Combines providers, selects best rate |
| `internal/cache/redis.go` | Redis caching layer |
| `internal/api/rest/handler.go` | REST HTTP handlers |
| `internal/api/grpchandler/server.go` | gRPC service implementation |
| `api/proto/rate.proto` | gRPC service definition |

## Configuration

See `configs/config.yaml` for Redis, HTTP (port 8080), gRPC (port 50051), and provider configuration.

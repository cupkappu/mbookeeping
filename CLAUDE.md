# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **monorepo with two Go microservices** for an accounting/bookkeeping application:

1. **rate_service** - Cryptocurrency exchange rate service (REST + gRPC)
2. **journal_service** - Double-entry accounting journal service (GraphQL)

The services communicate via gRPC: journal_service calls rate_service for currency conversion.

## Common Commands

```bash
# Start dependencies (Redis for rate_service, ClickHouse for journal_service)
docker-compose -f rate_service/docker-compose.dev.yaml up -d
docker-compose -f journal_service/docker-compose.dev.yaml up -d

# Build and run rate_service
cd rate_service && make run

# Build and run journal_service
cd journal_service && make run

# Run tests for a service
cd <service> && make test

# Run E2E tests for a service
cd <service> && make test-e2e
```

## Architecture

```
┌─────────────────────┐         gRPC          ┌─────────────────────┐
│   rate_service      │ ◄──────────────────►  │   journal_service   │
│   (REST :8080)      │    localhost:50051   │   (GraphQL :8080)   │
│   (gRPC :50051)     │                       │                     │
│                     │                       │                     │
│  - Redis cache      │                       │  - ClickHouse       │
│  - Rate providers   │                       │  - JWT auth         │
│  - Graph path find  │                       │  - Double-entry val │
└─────────────────────┘                       └─────────────────────┘
```

### Rate Service
- **Technology**: Go, chi/v5 (REST), gRPC, Redis, Zap logging
- **Key patterns**: Provider interface, Dijkstra graph path-finding, layered caching
- **Entry**: `rate_service/cmd/server/main.go`

### Journal Service
- **Technology**: Go, gqlgen (GraphQL), ClickHouse, JWT auth, shopspring/decimal
- **Key patterns**: Multi-tenancy (`tenants_{tenant_id}`), double-entry validation, repository pattern
- **Entry**: `journal_service/cmd/server/main.go`

## Service-Specific Guidance

Each service has its own CLAUDE.md with detailed commands and patterns:
- `rate_service/CLAUDE.md`
- `journal_service/CLAUDE.md`

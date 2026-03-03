# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go monorepo with 8 microservices + Next.js frontend for an accounting/bookkeeping application. Services communicate via gRPC; most expose dual REST+gRPC APIs. Each service has its own `go.mod` (no Go workspace). The shared `pkg/security` module provides JWT, rate limiting, audit logging, and tenant context.

## Common Commands

```bash
# Run all service tests (starts docker deps, runs tests, cleans up)
./run_tests.sh                    # unit tests only (default)
./run_tests.sh --e2e              # E2E tests
./run_tests.sh --all              # unit + integration + E2E

# Single service workflow
docker compose -f <service>/docker-compose.dev.yaml up -d
cd <service> && make run          # build + run
cd <service> && make test         # unit tests (go test -short)
cd <service> && make test-e2e     # E2E tests (requires running server)

# Run a single test
cd <service> && go test -v -run TestFunctionName ./internal/service/...

# Generate code
cd journal_service && go generate ./...    # GraphQL (gqlgen)
cd rate_service && make proto              # gRPC protobuf

# Frontend
cd frontend && npm run dev        # dev server :3000
cd frontend && npm run lint       # lint (also runs as `npm test`)
```

## Architecture

### Service Map & Ports

| Service | REST Port | gRPC Port | Storage | Protocol |
|---------|-----------|-----------|---------|----------|
| rate_service | 8080 | 50051 | Redis | REST + gRPC |
| journal_service | 8081 | 50052 | ClickHouse | GraphQL + gRPC |
| identity_service | 8082 | 50053 | PostgreSQL | REST + gRPC |
| transaction_service | — | 50053 | PostgreSQL | gRPC-only |
| social_service | 8083 | 50054 | PostgreSQL | REST + gRPC |
| category_service | 8084 | — | PostgreSQL | REST |
| report_service | 8085 | — | PostgreSQL | REST |
| admin_service | — | — | PostgreSQL | REST + gRPC |
| frontend | 3000 | — | — | Next.js |

### Inter-Service Dependencies (gRPC)

```
transaction_service → journal_service (50052), rate_service (50051), identity_service (50053)
report_service      → transaction_service, journal_service, category_service
frontend            → identity_service, rate_service, category_service (via REST/API routes)
```

Cross-module `replace` directives in `go.mod` enable local imports between services (e.g., `transaction_service` imports `journal_service` and `rate_service` proto clients).

### Shared Package: `pkg/security`

Separate Go module (`github.com/mbookeeping/pkg/security`) providing:
- `jwt_manager.go` — JWT token creation/validation
- `tenant_context.go` / `safe_context.go` — Multi-tenant context propagation
- `interceptor.go` — gRPC auth interceptor
- `rate_limiter.go` — Rate limiting
- `audit_logger.go` — Security audit logging

### Standard Service Layout

Every Go service follows this structure:
```
<service>/
├── cmd/server/main.go          # Entrypoint
├── configs/config.yaml         # Default config (CONFIG_PATH env to override)
├── configs/config_test.yaml    # Test config (where available)
├── docker-compose.dev.yaml     # Local dev dependencies
├── internal/
│   ├── api/                    # REST handlers, gRPC servers, or GraphQL resolvers
│   ├── service/                # Business logic
│   ├── repository/             # Database access (most services)
│   └── models/                 # Domain types
├── api/proto/                  # .proto files (gRPC services)
├── tests/e2e/                  # E2E tests (build tag: e2e)
└── Makefile
```

### Key Technical Details

- **REST framework**: chi/v5 (not gorilla/mux)
- **GraphQL**: gqlgen (journal_service only) — regenerate with `go generate ./...`
- **Database access**: Direct SQL (no ORM). PostgreSQL services use table prefix isolation (`identity_`, `transaction_`, `social_`, `category_` prefixes on a shared `mbookeeping` database)
- **journal_service multi-tenancy**: ClickHouse with per-tenant databases (`tenants_{tenant_id}.{table}`)
- **Double-entry validation**: `JournalEntryService.Create()` requires ≥2 lines, same currency, balanced debits/credits
- **rate_service path-finding**: Dijkstra's algorithm with `-log(rate)` weights for indirect currency conversion
- **E2E tests**: Use build tag `e2e` — run with `go test -tags=e2e ./tests/e2e/...`. transaction_service uses bufconn (in-process gRPC, no server needed)
- **Config**: YAML files in `configs/`. Override path with `CONFIG_PATH` env var or `-config` flag
- **Health endpoints**: All REST services expose `GET /health`
- **Security tests**: Cross-service security tests in `tests/security/` (auth bypass, SQL injection, data consistency)

### Frontend (Next.js)

- **Stack**: Next.js 14, React 18, Ant Design 5, Zustand (state), Axios (HTTP), dayjs
- **Structure**: `src/app/` (App Router), `src/components/` (charts, forms, layout, ui), `src/stores/auth.ts`, `src/lib/api.ts`
- **Routes**: `/login`, `/register`, `/dashboard` (accounts, categories, reports, settings, transactions)
- **API routes**: `src/app/api/` proxies to backend services (auth, categories, reports, transactions)

## Rules

1. **TDD Workflow**: Write tests first, then implement. Never write implementation without corresponding tests.
2. **Dependency Management**: All service dependencies must be in `docker-compose.dev.yaml` per service.
3. **Test Script**: When adding new services, update `run_tests.sh` SERVICES array.

## Service-Specific Guidance

Detailed service patterns in:
- `rate_service/CLAUDE.md` — Provider interface, graph path-finding, caching
- `journal_service/CLAUDE.md` — GraphQL, ClickHouse multi-tenancy, double-entry validation
- `transaction_service/CLAUDE.md` — gRPC-only, AA split algorithm

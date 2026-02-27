# PROJECT KNOWLEDGE BASE

**Generated:** 2026-02-01 07:15
**Commit:** 3659369cfd02dea12452bee4c6aedfd821e2656f
**Branch:** HEAD

## OVERVIEW

Go monorepo with 7 microservices + Next.js frontend for accounting/bookkeeping. Dual-protocol services (REST + gRPC) with GraphQL for journal entries.

## STRUCTURE

```
./
├── rate_service/          # Exchange rates (REST :8080 + gRPC :50051)
├── journal_service/       # Double-entry journal (GraphQL :8080) ⭐ COMPLEX
├── identity_service/      # Auth (REST :8080 + gRPC :50052)
├── transaction_service/   # Transaction splitting (gRPC :50053)
├── social_service/        # Friends, groups (REST :8080 + gRPC :50054)
├── category_service/      # Categories (REST :8080)
├── report_service/        # Reports (REST :8080)
└── frontend/              # Next.js + Ant Design (:3000)
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Rate/currency conversion | `rate_service/` | Redis cache, Dijkstra path-finding |
| Journal entries | `journal_service/` | ClickHouse, multi-tenant, double-entry |
| User auth | `identity_service/` | JWT, bcrypt |
| Split expenses | `transaction_service/` | AA algorithm |
| Service-to-service | gRPC on ports 50051-50054 | Most services use gRPC |

## CONVENTIONS

- **TDD**: Write tests first, then implementation (CLAUDE.md rule)
- **Entry point**: `cmd/server/main.go` for all services
- **Config**: `CONFIG_PATH` env var or `-config` flag
- **REST framework**: chi/v5 (NOT gorilla/mux)
- **Tests**: `make test` per service, `./run_tests.sh` for monorepo
- **Dependencies**: Add to `docker-compose.dev.yaml` per service

## ANTI-PATTERNS (THIS PROJECT)

- **NO**: Skip tests when fixing bugs
- **NO**: Add dependencies without updating docker-compose.dev.yaml
- **NO**: Create new services without updating `run_tests.sh`
- **NO**: Use `any` type in Go code
- **NO**: Skip double-entry validation in journal_service

## COMMANDS

```bash
# Run all tests
./run_tests.sh

# Run single service
cd <service> && make run

# Service tests
cd <service> && make test          # unit tests
cd <service> && make test-e2e      # E2E tests (where available)

# Service dependencies
docker-compose -f <service>/docker-compose.dev.yaml up -d
```

## CODE MAP

| Service | Go Files | Complexity | Key Patterns |
|---------|----------|------------|--------------|
| rate_service | 15 | Medium | Provider interface, Dijkstra |
| **journal_service** | **15** | **High** | GraphQL, ClickHouse, multi-tenant |
| identity_service | 7 | Medium | JWT, bcrypt |
| transaction_service | 6 | Medium | gRPC-only, AA split |
| social_service | 5 | Low | REST+gRPC |
| category_service | 5 | Low | REST-only |
| report_service | 5 | Low | REST-only |

## STORAGE

| Service | Database | Pattern |
|---------|----------|---------|
| rate_service | Redis | Key prefixing |
| journal_service | ClickHouse | `tenants_{tenant_id}.{table}` |
| identity_service | PostgreSQL | Standard |
| transaction_service | PostgreSQL | Standard |
| social_service | PostgreSQL | Standard |
| category_service | PostgreSQL | Standard |
| report_service | PostgreSQL | Standard |

## NOTES

- GraphQL resolvers: `journal_service/internal/graphql/`
- gRPC proto files: `{service}/api/proto/{service}/`
- Test coverage reports generated in some services
- `journal_service/TRASH/` contains deprecated files (see TRASH-FILES.md)

## Active Technologies
- Go 1.21+ (001-fix-security-audit-issues)
- PostgreSQL (identity, transaction, social, category, report services), ClickHouse (journal service), Redis (rate service caching) (001-fix-security-audit-issues)

## Recent Changes
- 001-fix-security-audit-issues: Added Go 1.21+

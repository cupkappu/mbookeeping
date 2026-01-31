# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a **Go monorepo with 7 microservices + Next.js frontend** for an accounting/bookkeeping application:

| Service | Protocol | Purpose |
|---------|----------|---------|
| **rate_service** | REST + gRPC | Cryptocurrency exchange rates, path-finding |
| **journal_service** | GraphQL | Double-entry accounting journal |
| **identity_service** | REST + gRPC | User auth, JWT tokens |
| **transaction_service** | gRPC | Transaction splitting, group management |
| **social_service** | REST + gRPC | Friend relationships, AA split groups |
| **category_service** | REST + gRPC | Transaction categories |
| **report_service** | REST | Financial reports, analytics |
| **frontend** | Next.js | React UI with Ant Design |

## Common Commands

```bash
# Start all service dependencies and run tests
./run_tests.sh

# Start dependencies for a specific service
docker-compose -f <service>/docker-compose.dev.yaml up -d

# Run a single service
cd <service> && make run

# Run tests for a service
cd <service> && make test

# Run linter
cd <service> && make lint

# Run E2E tests (where available)
cd <service> && make test-e2e
```

## Architecture

```
┌─────────────────────┐         gRPC          ┌─────────────────────┐
│   rate_service      │ ◄──────────────────►  │   journal_service   │
│   (REST :8080)      │    localhost:50051   │   (GraphQL :8080)   │
│   (gRPC :50051)     │                       │                     │
└─────────────────────┘                       └─────────────────────┘

┌─────────────────────┐         gRPC          ┌─────────────────────┐
│ identity_service    │ ◄──────────────────►  │ transaction_service │
│   (REST :8080)      │    localhost:50052   │   (gRPC :50053)     │
│   (gRPC :50052)     │                       │                     │
└─────────────────────┘                       └─────────────────────┘

┌─────────────────────┐         gRPC          ┌─────────────────────┐
│   social_service    │ ◄──────────────────►  │   category_service  │
│   (REST :8080)      │                       │   (REST :8080)      │
│   (gRPC :50054)     │                       │   (gRPC :50055)     │
└─────────────────────┘                       └─────────────────────┘

┌─────────────────────┐         REST          ┌─────────────────────┐
│   report_service    │ ◄──────────────────►  │      frontend       │
│   (REST :8080)      │                       │   (Next.js :3000)   │
└─────────────────────┘                       └─────────────────────┘
```

### Services

| Service | Tech | Storage | Key Patterns |
|---------|------|---------|--------------|
| rate_service | chi/v5, gRPC, Redis | Redis | Provider interface, Dijkstra path-finding |
| journal_service | gqlgen, ClickHouse | ClickHouse | Multi-tenancy, double-entry validation |
| identity_service | chi/v5, gRPC | PostgreSQL | JWT auth, bcrypt passwords |
| transaction_service | gRPC | PostgreSQL | AA split algorithm, group management |
| social_service | chi/v5, gRPC | PostgreSQL | Friend graph, expense splitting |
| category_service | chi/v5, gRPC | PostgreSQL | Category hierarchy, CRUD |
| report_service | chi/v5 | PostgreSQL | Aggregation queries, analytics |
| frontend | Next.js, Ant Design | - | React, TypeScript |

## Rules

1. **TDD Workflow**: For any feature or bug fix, **write tests first**, then implement code to pass tests. Never write implementation code without corresponding tests.
2. **Dependency Management**: All service dependencies must be added to `docker-compose.dev.yaml` in the respective service directory.
3. **Test Script**: When adding new services, update `run_tests.sh` to include them in the `SERVICES` array.

## Service-Specific Guidance

Each service has its own CLAUDE.md with detailed patterns and commands:
- `rate_service/CLAUDE.md`
- `journal_service/CLAUDE.md`
- `transaction_service/CLAUDE.md`

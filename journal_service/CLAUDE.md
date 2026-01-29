# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A GraphQL-based journal entry service for double-entry accounting, built with Go and ClickHouse. Multi-tenant architecture with isolated tenant databases (`tenants_{tenant_id}`).

## Commands

```bash
# Install dependencies and tools
make init

# Run development server
make run

# Run tests
go test ./... -v -cover

# Run linter
golangci-lint run ./...

# Build binary
go build -o bin/server ./cmd/server

# Run database migrations
go run ./cmd/migrate/main.go -config configs/config.yaml

# Regenerate GraphQL code after schema changes
go generate ./...
```

## Architecture

```
HTTP Request → GraphQL Resolver → Service Layer → Repository Layer → ClickHouse
                      ↓
              Auth Middleware (JWT/API Key)
```

**API Layer** (`internal/graphql/`): GraphQL resolvers, custom scalars (Date, Time, Decimal)
**Service Layer** (`internal/service/`): Business logic, double-entry validation
**Repository Layer** (`internal/repository/`): Database access abstraction

## Key Patterns

### Multi-Tenancy
- Tenant ID extracted from JWT claims or API key lookup
- All queries filtered by tenant_id
- Per-tenant table names: `tenants_{tenant_id}.{table}`

### Double-Entry Validation
`JournalEntryService.Create()` validates:
- At least 2 lines
- Same currency across all lines
- Total debits = total credits
- All referenced accounts exist

### Status Lifecycle
- Accounts: `ACTIVE` | `INACTIVE` | `CLOSED`
- Entries: `DRAFT` → `POSTED` | `VOIDED`

## Database (ClickHouse)

Tables per tenant: `accounts`, `journal_entries`, `journal_lines`
Primary key pattern: ReplacingMergeTree(updated_at) ORDER BY tenant-dependent keys

## GraphQL Endpoint

`POST /graphql`

Authentication:
- `Authorization: Bearer <jwt-token>`
- `X-API-Key: <api-key>`

See `docs/api.md` for full API documentation.

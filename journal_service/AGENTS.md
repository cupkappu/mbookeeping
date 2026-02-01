# JOURNAL SERVICE KNOWLEDGE BASE

**Generated:** 2026-02-01 07:15
**Parent:** ./AGENTS.md

## OVERVIEW

GraphQL-based double-entry accounting journal with ClickHouse storage. Multi-tenant architecture with isolated tenant databases.

## STRUCTURE

```
journal_service/
├── cmd/
│   ├── server/main.go     # Application entry
│   └── migrate/main.go    # Database migrations
├── internal/
│   ├── api/               # REST handlers (if any)
│   ├── config/            # Configuration loader
│   ├── graphql/           # GraphQL resolvers ⭐ FOCUS HERE
│   ├── models/            # Data models
│   ├── repository/        # Database access
│   └── service/           # Business logic
├── api/proto/             # gRPC definitions
├── configs/               # YAML configs
├── tests/                 # Unit, integration, e2e
├── migrations/            # ClickHouse migrations
├── docs/                  # API docs, plans
└── frontend/              # Embedded GraphQL playground
```

## WHERE TO LOOK

| Task | Location |
|------|----------|
| GraphQL resolvers | `internal/graphql/handler.go` + `resolver_*.go` |
| Business logic | `internal/service/journal.go` |
| Double-entry validation | `internal/service/journal.go:Create()` |
| Multi-tenant queries | `internal/repository/tenant_aware.go` |
| Custom scalars | `internal/graphql/scalars/` (Date, Time, Decimal) |
| Auth middleware | `internal/graphql/ctx.go` |

## KEY PATTERNS

### Multi-Tenancy
- Tenant ID from JWT claims or API key
- Table names: `tenants_{tenant_id}.accounts`, etc.
- All queries filtered by tenant_id

### Double-Entry Validation
`JournalEntryService.Create()` enforces:
- ≥2 journal lines
- Same currency across all lines
- Total debits = total credits
- All referenced accounts exist

### Status Lifecycle
- **Accounts**: `ACTIVE` | `INACTIVE` | `CLOSED`
- **Entries**: `DRAFT` → `POSTED` | `VOIDED`

### GraphQL
- Endpoint: `POST /graphql`
- Auth: `Authorization: Bearer <token>` or `X-API-Key`
- Custom scalars for Date, Time, Decimal

## ANTI-PATTERNS

- **NO**: Skip double-entry validation
- **NO**: Query without tenant_id filter
- **NO**: Use floating-point for money (use shopspring/decimal)
- **NO**: Modify TRASH/ directory contents

## COMMANDS

```bash
make init              # Install deps + tools
make run               # Run development server
make test              # Unit tests
make test-integration  # Integration tests
make test-e2e          # E2E tests (uses test containers)
go test ./... -v -cover
go generate ./...      # Regenerate GraphQL code
golint run ./...       # Linter
```

## COVERAGE REPORTS

- `coverage.out` - Full coverage
- `coverage_full.out` - All tests
- `coverage_integration.out` - Integration only
- `coverage_internal.out` - Internal packages only
- `coverage_service.out` - Service layer only

## DEVIATIONS FROM STANDARD

- **GraphQL** instead of REST for primary API
- **ClickHouse** instead of PostgreSQL/MySQL
- **Tenant-isolated tables** (`tenants_{id}.table`) vs shared schema with tenant_id column
- **Migrations** separate binary (`migrate`) vs migrate-on-start

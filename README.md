# mbookeeping

A production-ready, multi-tenant accounting and bookkeeping platform built as a Go microservices monorepo with a Next.js frontend.

## Features

- **Multi-currency support** — real-time exchange rates with Dijkstra-based indirect conversion
- **Double-entry bookkeeping** — enforced balanced journal entries across all transactions
- **Multi-tenancy** — full tenant isolation at the database layer (per-tenant ClickHouse databases, table-prefix PostgreSQL isolation)
- **JWT authentication** — secure token-based auth with rate limiting and audit logging
- **Financial reports** — balance sheets, income statements, monthly stats per tenant
- **Kubernetes-ready** — full Helm chart with Bitnami dependencies

## Architecture

8 Go microservices + Next.js frontend communicating over gRPC, with dual REST+gRPC APIs on most services.

```
┌──────────────────────────────────────────────────────────┐
│                    Frontend (Next.js :3000)               │
└──────────────┬───────────────────────────────────────────┘
               │ REST / API Routes
┌──────────────▼──────────────────────────────────────────────────────────┐
│                        Microservices                                     │
│                                                                          │
│  identity_service  rate_service  journal_service  transaction_service    │
│    REST :8082        REST :8080    GraphQL :8081     gRPC only :50053    │
│    gRPC :50053       gRPC :50051   gRPC :50052                           │
│                                                                          │
│  social_service   category_service  report_service   admin_service       │
│    REST :8083       REST :8084        REST :8085        REST+gRPC        │
│    gRPC :50054                                                           │
└────────────────────────────┬────────────────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────────────┐
│                          Data Layer                                      │
│   PostgreSQL :5432    Redis :6379    ClickHouse :8123                    │
└─────────────────────────────────────────────────────────────────────────┘
```

### Service Responsibilities

| Service | Purpose | Storage |
|---------|---------|---------|
| `identity_service` | User auth, registration, JWT issuance | PostgreSQL |
| `rate_service` | Currency exchange rates, graph path-finding | Redis |
| `journal_service` | Double-entry ledger, journal entries | ClickHouse |
| `transaction_service` | Financial transactions, account splits | PostgreSQL |
| `category_service` | Expense/income categories | PostgreSQL |
| `report_service` | Balance sheets, income statements | PostgreSQL |
| `social_service` | User profiles, social features | PostgreSQL |
| `admin_service` | Admin operations | PostgreSQL |

### Key Technical Details

- **gRPC inter-service communication** with shared `pkg/security` module for JWT, rate limiting, and audit logging
- **rate_service** uses Dijkstra's algorithm with `-log(rate)` weights for indirect currency conversion
- **journal_service** enforces double-entry rules: ≥2 lines, same currency, balanced debits/credits
- **transaction_service** is gRPC-only (no REST API)
- **Per-tenant ClickHouse databases**: `tenants_{tenant_id}.journal_entries`
- **Shared PostgreSQL** with table-prefix isolation per service (`identity_`, `transaction_`, `social_`, `category_`)

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.21+
- Node.js 18+ (frontend)

### Run Everything

```bash
# Start all services and infrastructure
docker-compose up -d --build

# Check health
curl http://localhost:8080/health   # rate_service
curl http://localhost:8082/health   # identity_service
curl http://localhost:8084/health   # category_service
curl http://localhost:8085/health   # report_service

# Frontend
open http://localhost:3000
```

### Run Tests

```bash
# Unit tests for all services
./run_tests.sh

# Integration + E2E tests
./run_tests.sh --e2e
./run_tests.sh --all

# Single service
cd identity_service && make test

# Single test function
cd identity_service && go test -v -run TestFunctionName ./internal/service/...
```

### Local Development (single service)

```bash
# Start dependencies for a service
docker compose -f identity_service/docker-compose.dev.yaml up -d

# Build and run
cd identity_service && make run

# Frontend
cd frontend && npm run dev
```

## Deployment

### Docker Compose

```bash
docker-compose up -d --build
docker-compose ps
docker-compose logs -f service_name
docker-compose down
```

### Kubernetes (Helm)

```bash
# Add Bitnami charts
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update

# Install (set a strong JWT secret)
helm install mbookeeping ./helm/mbookeeping \
  --namespace mbookeeping \
  --create-namespace \
  --set global.jwtSecret="your-super-secret-jwt-key-minimum-32-chars"

# Upgrade
helm upgrade mbookeeping ./helm/mbookeeping \
  --namespace mbookeeping \
  -f custom-values.yaml

# Uninstall
helm uninstall mbookeeping --namespace mbookeeping
```

See [helm/mbookeeping/README.md](helm/mbookeeping/README.md) for full Helm configuration options.

## Project Structure

```
mbookeeping/
├── admin_service/          # Admin operations service
├── category_service/       # Expense/income categories
├── frontend/               # Next.js frontend (App Router)
├── identity_service/       # User authentication & JWT
├── journal_service/        # Double-entry ledger (GraphQL + gRPC)
├── rate_service/           # Currency exchange rates
├── report_service/         # Financial reports
├── social_service/         # User profiles
├── transaction_service/    # Transactions (gRPC-only)
├── pkg/security/           # Shared JWT, rate limiting, audit logging
├── tests/                  # Cross-service security & integration tests
├── helm/mbookeeping/       # Kubernetes Helm chart
├── docker-compose.yaml     # Full stack compose file
└── run_tests.sh            # Test runner script
```

Each service follows this layout:
```
<service>/
├── cmd/server/main.go      # Entrypoint
├── configs/config.yaml     # Default config (CONFIG_PATH env to override)
├── internal/
│   ├── api/                # REST handlers / gRPC servers / GraphQL resolvers
│   ├── service/            # Business logic
│   ├── repository/         # Database access
│   └── models/             # Domain types
├── api/proto/              # Protobuf definitions
├── tests/e2e/              # E2E tests (build tag: e2e)
└── Makefile
```

## Configuration

All services read from `configs/config.yaml`. Override with the `CONFIG_PATH` env var.

Key environment variables:

```bash
# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=mbookeeping

# gRPC addresses
JOURNAL_SERVICE_ADDR=journal_service:50052
RATE_SERVICE_ADDR=rate_service:50051
IDENTITY_SERVICE_ADDR=identity_service:50053

# Security
JWT_SECRET=your-secret-key
```

## Security

- JWT-based authentication enforced via gRPC interceptors on all inter-service calls
- Rate limiting on public endpoints
- Audit logging for security-sensitive operations
- Cross-service security tests in `tests/security/` (auth bypass, SQL injection, data consistency)
- Multi-tenant isolation: ClickHouse per-tenant databases, PostgreSQL table-prefix separation

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend services | Go 1.21, chi/v5 (REST), gRPC |
| GraphQL | gqlgen (journal_service) |
| Frontend | Next.js 14, React 18, Ant Design 5 |
| State management | Zustand |
| Databases | PostgreSQL 15, Redis 7, ClickHouse 23.8 |
| Container orchestration | Docker Compose, Kubernetes + Helm |
| Testing | Go testing, bufconn (in-process gRPC) |

## Development Notes

- **TDD**: Tests are written before implementation. Run `make test` before `make run`.
- **No Go workspace** — each service has its own `go.mod`. Cross-service imports use `replace` directives.
- **GraphQL codegen**: `cd journal_service && go generate ./...`
- **Proto codegen**: `cd rate_service && make proto`
- **Health endpoints**: All REST services expose `GET /health`

## License

MIT

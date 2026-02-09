# Implementation Plan: Fix Security Audit Issues

**Branch**: `001-fix-security-audit-issues` | **Date**: 2026-02-09 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-fix-security-audit-issues/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

[Extract from feature spec: primary requirement + technical approach from research]

## Technical Context

**Language/Version**: Go 1.21+  
**Primary Dependencies**: 
- gRPC (google.golang.org/grpc)
- GraphQL (自定义解析器)
- JWT (github.com/golang-jwt/jwt/v5)
- PostgreSQL (lib/pq 或 jackc/pgx)
- ClickHouse (ClickHouse/clickhouse-go/v2)
- Redis (go-redis/redis)
- Chi Router (go-chi/chi/v5)
**Storage**: PostgreSQL (identity, transaction, social, category, report services), ClickHouse (journal service), Redis (rate service caching)  
**Testing**: go test, testify, httptest  
**Target Platform**: Linux server (Docker containers)
**Project Type**: Multi-service microservices architecture (7 services)  
**Performance Goals**: 
- API latency p95 < 200ms
- Support 1000+ concurrent users
- Graceful shutdown within 30 seconds
**Constraints**: 
- Backward compatibility for existing clients
- Zero downtime deployment
- Multi-tenant data isolation (hard requirement)
**Scale/Scope**: 
- 7 microservices
- 60+ files to modify across services
- Estimated 4 weeks implementation
- Production deployment requires phased rollout

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Gate Evaluation

**NOTE**: The constitution.md file is currently a template. Based on project conventions from AGENTS.md and codebase analysis:

#### Principle I: TDD (Test-First) - VIOLATION DETECTED ⚠️
- **Current State**: Tests exist but were written after implementation
- **Required Action**: Add security-focused tests BEFORE implementing fixes
- **Justification**: This is a security hardening project, not new feature development

#### Principle II: Service Isolation - PASS ✅
- Each microservice is self-contained
- Clear boundaries between services
- Services communicate via gRPC/REST

#### Principle III: Multi-Tenant Security - CRITICAL VIOLATION ❌
- **Current State**: SQL injection vulnerabilities exist
- **Required Action**: Immediate remediation required
- **Justification**: Financial data isolation is non-negotiable

#### Complexity Tracking
- **Files Changed**: 60+ across 7 services
- **Risk Level**: HIGH (security fixes in production)
- **Mitigation**: Phased rollout with comprehensive testing

## Project Structure

### Documentation (this feature)

```text
specs/001-fix-security-audit-issues/
├── plan.md              # This file
├── research.md          # Phase 0 output - Security best practices
├── data-model.md        # Phase 1 output - Security entities
├── quickstart.md        # Phase 1 output - Secure deployment guide
├── contracts/           # Phase 1 output - API contracts
│   ├── auth-api.yaml
│   └── rate-limit.yaml
└── tasks.md             # Phase 2 output - Implementation tasks
```

### Source Code (repository root)

```text
# Multi-service microservices architecture
/
├── identity_service/          # Auth (REST :8080 + gRPC :50052)
│   ├── cmd/server/
│   ├── internal/
│   │   ├── api/rest/
│   │   ├── api/grpchandler/
│   │   ├── service/          # JWT service (NEEDS FIX)
│   │   └── repository/
│   └── configs/              # Hardcoded secrets (NEEDS FIX)
│
├── journal_service/           # Double-entry journal (GraphQL :8080)
│   ├── cmd/server/
│   ├── internal/
│   │   ├── graphql/          # SQL injection (NEEDS FIX)
│   │   ├── service/          # Race conditions (NEEDS FIX)
│   │   └── repository/
│   └── configs/
│
├── rate_service/             # Exchange rates (REST :8080 + gRPC :50051)
│   ├── cmd/server/
│   └── internal/
│       └── service/          # Mutex shadowing (NEEDS FIX)
│
├── transaction_service/      # Transaction splitting (gRPC :50053)
│   ├── cmd/server/
│   └── internal/
│
├── social_service/           # Friends, groups (REST :8080 + gRPC :50054)
│   └── cmd/server/
│
├── category_service/         # Categories (REST :8080)
│   ├── cmd/server/
│   └── internal/repository/  # No connection pool (NEEDS FIX)
│
├── report_service/           # Reports (REST :8080)
│   └── cmd/server/
│
└── frontend/                 # Next.js + Ant Design (:3000)
```

**Structure Decision**: Multi-service microservices with shared security patterns.
Security fixes will be implemented per-service with shared libraries where appropriate.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |

---

description: "Task list for security audit fixes implementation"

---

# Tasks: Fix Security Audit Issues

**Branch**: `001-fix-security-audit-issues`  
**Input**: Design documents from `/specs/001-fix-security-audit-issues/`  
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Security-focused tests included per TDD requirements from Constitution Check

**Organization**: Tasks grouped by user story and service to enable parallel implementation across 7 microservices

---

## User Stories & Dependencies

```
US1: Fix SQL Injection (P1) ──┬──┐
                              │  │
US2: gRPC Auth Interceptor (P1)  │  │ (US1 provides tenant isolation)
                              │  │
US3: Data Consistency (P1) ───┘  │ (US1 provides safe queries)
                                 │
US4: Graceful Shutdown (P2) ─────┘ (Independent, can run in parallel)
```

**Parallel Opportunities**: 
- US1, US2, US3 can have parallel work within each service
- US4 is completely independent and can be done in parallel with all others
- Each service's implementation can be done in parallel once shared libraries are ready

---

## Phase 1: Setup (Shared Security Infrastructure)

**Purpose**: Create shared security libraries and configuration that all services will use

**Deliverables**:
- Shared security package with JWT, rate limiting, and audit utilities
- Redis token store implementation
- Security middleware that works across gRPC and HTTP

- [ ] T001 Create shared security library structure at `pkg/security/`
- [ ] T002 [P] Define TokenStore interface in `pkg/security/token_store.go`
- [ ] T003 [P] Implement RedisTokenStore in `pkg/security/redis_token_store.go`
- [ ] T004 Create JWTManager with JTI support in `pkg/security/jwt_manager.go`
- [ ] T005 [P] Define Claims structure with validation in `pkg/security/claims.go`
- [ ] T006 Implement rate limiter with Redis backend in `pkg/security/rate_limiter.go`
- [ ] T007 [P] Create audit logger interface in `pkg/security/audit_logger.go`
- [ ] T008 Implement PostgreSQL audit log repository in `pkg/security/audit_repository.go`
- [ ] T009 Create SecurityConfig loader from environment in `pkg/security/config.go`
- [ ] T010 [P] Add tenant context helpers in `pkg/security/tenant_context.go`
- [ ] T011 Create type-safe context value accessors in `pkg/security/safe_context.go`

**Checkpoint**: Shared security libraries ready, can be imported by all services

---

## Phase 2: Foundational (Critical Prerequisites)

**Purpose**: Infrastructure that MUST be complete before user stories can be safely implemented

**⚠️ CRITICAL**: These tasks block ALL user stories - complete first

### Configuration & Secrets Management (Required by ALL services)

- [ ] T012 [P] Remove hardcoded JWT secrets from `identity_service/configs/config.yaml`
- [ ] T013 [P] Remove hardcoded JWT secrets from `journal_service/configs/config.yaml`
- [ ] T014 [P] Remove hardcoded passwords from all service configs
- [ ] T015 Create environment variable loader in each service's `internal/config/`
- [ ] T016 Add configuration validation (fail on default secrets) in `internal/config/validate.go`

### Database Connection Pool (Required by US1, US3)

- [ ] T017 [P] Configure connection pool in `identity_service/internal/repository/db.go`
- [ ] T018 [P] Configure connection pool in `journal_service/internal/repository/clickhouse.go`
- [ ] T019 [P] Configure connection pool in `category_service/internal/repository/db.go`
- [ ] T020 [P] Configure connection pool in `transaction_service/internal/repository/db.go`
- [ ] T021 [P] Configure connection pool in `social_service/internal/repository/db.go`
- [ ] T022 [P] Configure connection pool in `report_service/internal/repository/db.go`
- [ ] T023 [P] Configure connection pool in `admin_service/internal/repository/db.go`

### Error Handling Infrastructure (Required by ALL)

- [ ] T024 Fix ignored logger initialization errors in `transaction_service/cmd/server/main.go`
- [ ] T025 [P] Fix all `_ = function()` patterns across all services
- [ ] T026 Create centralized error handling middleware in `pkg/errors/`

**Checkpoint**: Foundation ready - user stories can now be implemented safely

---

## Phase 3: User Story 1 - Fix SQL Injection (Priority: P1) 🎯 MVP

**Goal**: Replace all vulnerable `fmt.Sprintf` SQL queries with parameterized queries, implement tenant validation

**Independent Test**:
- SQLMap scan shows zero injection vulnerabilities
- Tenant isolation tests pass (one tenant cannot access another's data)
- All repository tests pass with new query patterns

### Security Tests (MUST PASS before implementation - TDD)

- [ ] T027 [P] [US1] Create SQL injection test suite in `tests/security/sql_injection_test.go`
- [ ] T028 [P] [US1] Add tenant isolation tests in `tests/security/tenant_isolation_test.go`
- [ ] T029 [P] [US1] Create parameterized query validation tests in each service's `repository/*_test.go`

### Implementation - SQL Injection Fixes

**Journal Service (CRITICAL - ClickHouse)**:
- [ ] T030 [US1] Fix SQL injection in `journal_service/internal/repository/tenant_aware.go` List method
- [ ] T031 [US1] Fix SQL injection in `journal_service/internal/repository/account.go` List method
- [ ] T031 [US1] Fix SQL injection in `journal_service/internal/repository/journal.go` List method
- [ ] T032 [US1] Add tenant_id validation helper in `journal_service/internal/repository/validation.go`
- [ ] T033 [US1] Fix tenant isolation in `journal_service/internal/repository/journal.go` GetLinesByEntryID
- [ ] T034 [US1] Update ClickHouse queries to use `FINAL` keyword in `journal_service/internal/repository/tenant_aware.go`

**Category Service**:
- [ ] T035 [US1] Fix SQL injection in `category_service/internal/repository/category.go` line 133

**Identity Service**:
- [ ] T036 [US1] Validate all user input queries in `identity_service/internal/repository/`

### Implementation - GraphQL Security

- [ ] T037 [US1] Fix GraphQL middleware to reject empty tenantID in `journal_service/internal/graphql/middleware.go`
- [ ] T038 [US1] Add tenant context validation in `journal_service/internal/graphql/handler.go`
- [ ] T039 [US1] Replace naive string-matching parser in `journal_service/internal/graphql/handler.go`
- [ ] T040 [US1] Add authorization to tenants query in `journal_service/internal/graphql/handler.go`

### Implementation - Safe Type Assertions

- [ ] T041 [P] [US1] Fix unsafe type assertions in `category_service/internal/api/rest/handler.go`
- [ ] T042 [P] [US1] Fix unsafe type assertions in `report_service/internal/api/rest/handler.go`

**Checkpoint**: SQL injection vulnerabilities eliminated, tenant isolation enforced

---

## Phase 4: User Story 2 - gRPC Authentication Interceptor (Priority: P1) 🎯 MVP

**Goal**: Add unified authentication interceptor to ALL gRPC services

**Independent Test**:
- Unauthenticated gRPC calls return UNAUTHENTICATED status
- Valid JWT tokens grant access
- Expired tokens are rejected
- Public methods (login/register) bypass auth

### Security Tests (MUST PASS before implementation)

- [ ] T043 [P] [US2] Create gRPC auth interceptor test suite in `pkg/security/interceptor_test.go`
- [ ] T044 [P] [US2] Add unauthenticated request tests in each service's `grpchandler/*_test.go`
- [ ] T045 [P] [US2] Create JWT validation tests in `pkg/security/jwt_manager_test.go`

### Implementation - Auth Interceptor

- [ ] T046 [US2] Create unified AuthInterceptor in `pkg/security/interceptor.go`
- [ ] T047 [P] [US2] Add JWT validation logic with signature, expiration, issuer checks
- [ ] T048 [P] [US2] Implement public method whitelist configuration
- [ ] T049 [US2] Add token revocation check in interceptor
- [ ] T050 [US2] Add audit logging for auth failures in interceptor

### Implementation - Service Integration

- [ ] T051 [US2] Add auth interceptor to `identity_service/cmd/server/main.go` gRPC server
- [ ] T052 [US2] Add auth interceptor to `journal_service/cmd/server/main.go` gRPC server
- [ ] T053 [US2] Add auth interceptor to `transaction_service/cmd/server/main.go` gRPC server
- [ ] T054 [US2] Add auth interceptor to `social_service/cmd/server/main.go` gRPC server
- [ ] T055 [US2] Add auth interceptor to `rate_service/cmd/server/main.go` gRPC server
- [ ] T056 [US2] Add auth interceptor to `admin_service/cmd/server/main.go` gRPC server

### Implementation - JWT Service Enhancement

- [ ] T057 [US2] Add JTI generation to JWT in `identity_service/internal/service/jwt.go`
- [ ] T058 [US2] Add audience validation to JWT in `identity_service/internal/service/jwt.go`
- [ ] T059 [US2] Add issuer validation to JWT in `identity_service/internal/service/jwt.go`
- [ ] T060 [US2] Implement token revocation endpoint in `identity_service/internal/api/rest/handler.go`

**Checkpoint**: All gRPC services protected by authentication, token revocation working

---

## Phase 5: User Story 3 - Fix Data Consistency (Priority: P1) 🎯 MVP

**Goal**: Fix race conditions in account balance updates, implement transaction-like behavior for journal entries

**Independent Test**:
- Concurrent posting tests pass without balance corruption
- Partial failure scenarios properly rollback
- Trial balance always balanced

### Security Tests (MUST PASS before implementation)

- [ ] T061 [P] [US3] Create concurrent balance update tests in `journal_service/tests/concurrency_test.go`
- [ ] T062 [P] [US3] Add partial failure simulation tests in `journal_service/tests/transaction_test.go`
- [ ] T063 [P] [US3] Create trial balance validation tests in `journal_service/tests/trial_balance_test.go`

### Implementation - Race Condition Fix

- [ ] T064 [US3] Add version field to Account model in `journal_service/internal/models/account.go`
- [ ] T065 [US3] Implement optimistic locking in `journal_service/internal/repository/account.go` UpdateBalance
- [ ] T066 [US3] Fix race condition in `journal_service/internal/service/journal.go` updateAccountBalances
- [ ] T067 [US3] Add retry logic for version conflicts in balance updates

### Implementation - Transaction Support

- [ ] T068 [US3] Add compensating transaction logic in `journal_service/internal/service/journal.go` Create
- [ ] T069 [US3] Implement entry rollback on line creation failure
- [ ] T070 [US3] Add orphaned record cleanup job in `journal_service/cmd/cleanup/main.go`
- [ ] T071 [US3] Fix account status validation in `journal_service/internal/service/journal.go`

### Implementation - ClickHouse Consistency

- [ ] T072 [US3] Add `FINAL` keyword to all ClickHouse SELECT queries
- [ ] T073 [US3] Implement eventual consistency monitoring in `journal_service/internal/monitoring/consistency.go`

**Checkpoint**: Race conditions eliminated, data consistency guaranteed

---

## Phase 6: User Story 4 - Graceful Shutdown (Priority: P2)

**Goal**: Implement graceful shutdown for all HTTP and gRPC servers

**Independent Test**:
- SIGTERM signal triggers graceful shutdown
- In-flight requests complete before shutdown
- gRPC GracefulStop is called
- Resources properly released

### Security Tests (MUST PASS before implementation)

- [ ] T074 [P] [US4] Create graceful shutdown test in each service's `cmd/server/main_test.go`
- [ ] T075 [P] [US4] Add resource leak detection tests

### Implementation - Graceful Shutdown

**Journal Service**:
- [ ] T076 [US4] Implement coordinated shutdown in `journal_service/cmd/server/main.go`
- [ ] T077 [US4] Add gRPC GracefulStop call on shutdown
- [ ] T078 [US4] Add HTTP server Shutdown with timeout

**Identity Service**:
- [ ] T079 [US4] Implement graceful shutdown in `identity_service/cmd/server/main.go`

**Rate Service**:
- [ ] T080 [US4] Implement graceful shutdown in `rate_service/cmd/server/main.go`
- [ ] T081 [US4] Add worker goroutine cleanup in `rate_service/internal/cache/redis.go`

**Transaction Service**:
- [ ] T082 [US4] Implement graceful shutdown in `transaction_service/cmd/server/main.go`

**Social Service**:
- [ ] T083 [US4] Implement graceful shutdown in `social_service/cmd/server/main.go`

**Category Service**:
- [ ] T084 [US4] Implement graceful shutdown in `category_service/cmd/server/main.go`
- [ ] T085 [US4] Fix ignored HTTP shutdown error

**Report Service**:
- [ ] T086 [US4] Implement graceful shutdown in `report_service/cmd/server/main.go`

**Admin Service**:
- [ ] T087 [US4] Implement graceful shutdown in `admin_service/cmd/server/main.go`

**Checkpoint**: All services shut down gracefully, no request loss

---

## Phase 7: Polish & Cross-Cutting Security Hardening

**Purpose**: Apply remaining security requirements and cleanup

### CORS Configuration (FR-005)

- [ ] T088 [P] Fix CORS wildcard in `journal_service/cmd/server/main.go`
- [ ] T089 [P] Add allowed origins configuration to all services
- [ ] T090 [P] Create CORS middleware with strict validation

### Rate Limiting (FR-006)

- [ ] T091 [P] Add rate limiter middleware to `identity_service/internal/api/rest/handler.go`
- [ ] T092 [P] Add rate limiting to auth endpoints (login, register)
- [ ] T093 [P] Configure rate limits per endpoint type

### Password Security (FR-007)

- [ ] T094 [P] Add bcrypt cost configuration in `identity_service/internal/service/password.go`
- [ ] T095 [P] Add password max length validation
- [ ] T096 [P] Implement secure password policy checks

### Sensitive Data Cleanup (FR-008)

- [ ] T097 [P] Remove JWT logging from `journal_service/cmd/server/main.go`
- [ ] T098 [P] Remove API key logging from `journal_service/cmd/server/main.go`
- [ ] T099 [P] Create log sanitization middleware in `pkg/security/log_sanitizer.go`
- [ ] T100 [P] Apply log sanitization to all services

### HTTP Client Timeouts (FR-015)

- [ ] T101 [P] Add timeout to HTTP client in `admin_service/internal/client/identity_client.go`
- [ ] T102 [P] Add ClickHouse connection timeout in `journal_service/internal/repository/clickhouse.go`

### Error Handling (FR-016, FR-017, FR-018)

- [ ] T103 [P] Fix panic calls in `journal_service/internal/graphql/scalars.go`
- [ ] T104 [P] Replace all unsafe type assertions across services
- [ ] T105 [P] Add proper error wrapping with context

### Audit Logging (Cross-cutting)

- [ ] T106 [P] Implement audit log middleware for HTTP APIs
- [ ] T107 [P] Implement audit interceptor for gRPC APIs
- [ ] T108 [P] Create audit log database migration

**Checkpoint**: All security requirements (FR-001 to FR-022) implemented

---

## Task Summary

### By Phase

| Phase | Task Count | Description |
|-------|------------|-------------|
| Phase 1: Setup | 11 | Shared security libraries |
| Phase 2: Foundation | 17 | Config, connection pools, error handling |
| Phase 3: US1 SQL Injection | 16 | SQL fixes, GraphQL security |
| Phase 4: US2 gRPC Auth | 20 | Auth interceptor, JWT enhancements |
| Phase 5: US3 Data Consistency | 14 | Race conditions, transactions |
| Phase 6: US4 Graceful Shutdown | 16 | Shutdown across 7 services |
| Phase 7: Polish | 21 | CORS, rate limiting, logging |
| **TOTAL** | **115** | |

### By Service

| Service | Tasks | Focus Areas |
|---------|-------|-------------|
| identity_service | 15 | JWT, auth endpoints, config |
| journal_service | 28 | SQL injection, GraphQL, data consistency |
| rate_service | 12 | Auth interceptor, graceful shutdown |
| transaction_service | 10 | Auth interceptor, connection pool |
| social_service | 10 | Auth interceptor, connection pool |
| category_service | 11 | SQL injection, type assertions |
| report_service | 9 | Type assertions, graceful shutdown |
| admin_service | 10 | Auth interceptor, HTTP client |
| Shared (pkg/) | 20 | Security libraries, middleware |

### Parallel Opportunities

**Can run in parallel**:
- All Phase 1 setup tasks (T001-T011) - different files
- All connection pool configurations (T017-T023) - per service
- SQL injection fixes per service (T030-T036) - different repositories
- Auth interceptor integration per service (T051-T056)
- Graceful shutdown per service (T076-T087)
- All polish tasks (T088-T108) - different concerns

**Dependencies**:
- Phase 1 must complete before Phase 2
- Phase 2 must complete before Phases 3, 4, 5
- Phase 3 provides foundation for Phase 5 (data consistency needs safe queries)
- Phase 6 is completely independent

### Testing Strategy

- **Unit tests**: Each repository/service has parallel test tasks
- **Security tests**: SQL injection, auth bypass tests
- **Integration tests**: gRPC auth flow, data consistency
- **Contract tests**: API contracts verified
- **Manual verification**: Use quickstart.md test scenarios

### MVP Scope Recommendation

**MVP (Minimum Viable Product)**: Complete **Phase 3 (US1 - SQL Injection)** only

**Rationale**:
- SQL injection is the most critical vulnerability
- Provides immediate security value
- Blocks other stories (foundation for data consistency)
- Can be deployed independently

**Post-MVP Priority**:
1. Phase 4 (US2 - gRPC Auth) - blocks unauthorized access
2. Phase 5 (US3 - Data Consistency) - prevents financial errors
3. Phase 6 (US4 - Graceful Shutdown) - operational stability
4. Phase 7 (Polish) - complete security hardening

---

## Implementation Notes

### Critical Path

```
T001-T011 (Setup) → T012-T026 (Foundation) → T030-T042 (US1 SQL Fix) → MVP READY
                                      ↓
                           T043-T060 (US2 Auth) →
                                      ↓
                           T061-T073 (US3 Consistency) →
                                      ↓
                           T074-T087 (US4 Shutdown) →
                                      ↓
                           T088-T108 (Polish) → PRODUCTION READY
```

### Risk Mitigation

1. **Breaking Changes**: Auth interceptor must not break existing clients
   - Solution: Add `AUTH_INTERCEPTOR_ENABLED` flag, enable gradually

2. **Performance Impact**: Parameterized queries may have different performance
   - Solution: Benchmark before/after, optimize query patterns

3. **Migration Complexity**: 7 services need coordinated deployment
   - Solution: Deploy US1 per service, not all at once

### Success Criteria per Phase

- **Phase 1**: Shared package compiles, tests pass
- **Phase 2**: All services start with new config, no hardcoded secrets
- **Phase 3**: SQLMap scan shows zero vulnerabilities
- **Phase 4**: Unauthenticated gRPC calls blocked, authenticated pass
- **Phase 5**: 100 concurrent balance updates result in correct values
- **Phase 6**: Zero dropped requests during rolling restart
- **Phase 7**: All security requirements (FR-001 to FR-022) verified

---

**Document Generated**: 2026-02-09  
**Total Tasks**: 115  
**Estimated Effort**: 4 weeks (2 developers)  
**MVP Duration**: 1 week


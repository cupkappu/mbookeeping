# Data Model: Security Entities

**Feature**: Fix Security Audit Issues  
**Date**: 2026-02-09  
**Branch**: 001-fix-security-audit-issues

---

## Overview

This document defines the data models for security-related entities introduced as part of the security hardening initiative. These entities support:

- gRPC authentication and authorization
- Token revocation/blacklist
- Rate limiting
- Audit logging
- Multi-tenant security

---

## Core Security Entities

### 1. AuthInterceptor

**Purpose**: gRPC interceptor for JWT authentication across all services.

```go
type AuthInterceptor struct {
    // Dependencies
    JWTManager      *JWTManager           // Token validation service
    TokenStore      TokenStore            // Token revocation storage
    
    // Configuration
    PublicMethods   map[string]bool       // Methods that don't require auth
    RequiredRoles   map[string][]string   // Role requirements per method
    
    // Behavior
    SkipAuth        bool                  // For testing only (default: false)
}
```

**Configuration Fields**:

| Field | Type | Description |
|-------|------|-------------|
| `JWTManager` | `*JWTManager` | Service for token generation and validation |
| `TokenStore` | `TokenStore` | Interface for token revocation storage |
| `PublicMethods` | `map[string]bool` | Whitelist of public gRPC methods |
| `RequiredRoles` | `map[string][]string` | RBAC: map[method]required_roles |

**Public Methods Example**:
```go
publicMethods := map[string]bool{
    "/identity.IdentityService/Register": true,
    "/identity.IdentityService/Login":    true,
    "/grpc.health.v1.Health/Check":       true,
}
```

---

### 2. JWTManager

**Purpose**: Manages JWT token lifecycle with enhanced security features.

```go
type JWTManager struct {
    // Secrets (loaded from environment)
    Secret          []byte                // HMAC secret for signing
    
    // Token configuration
    AccessTokenTTL  time.Duration         // Access token lifetime (default: 24h)
    RefreshTokenTTL time.Duration         // Refresh token lifetime (default: 7d)
    Issuer          string                // Token issuer claim
    Audience        string                // Expected audience claim
    
    // Storage
    TokenStore      TokenStore            // For revocation checking
}
```

**Configuration Fields**:

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Secret` | `[]byte` | Required | HMAC secret (min 32 bytes) |
| `AccessTokenTTL` | `time.Duration` | 24h | Short-lived access token |
| `RefreshTokenTTL` | `time.Duration` | 7d | Long-lived refresh token |
| `Issuer` | `string` | "identity_service" | Token issuer |
| `Audience` | `string` | "accounting_services" | Expected audience |
| `TokenStore` | `TokenStore` | Required | Revocation storage |

---

### 3. Claims

**Purpose**: Custom JWT claims with security enhancements.

```go
type Claims struct {
    // User identity
    UserID          string                `json:"user_id"`
    TenantID        string                `json:"tenant_id"`
    Email           string                `json:"email"`
    Roles           []string              `json:"roles"`
    
    // Security features
    JTI             string                `json:"jti"`  // Token ID for revocation
    
    // Standard claims
    jwt.RegisteredClaims
}
```

**Claims Fields**:

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `UserID` | `string` | Yes | Unique user identifier |
| `TenantID` | `string` | Yes | Multi-tenant isolation |
| `Email` | `string` | Yes | User email (for identification) |
| `Roles` | `[]string` | Yes | User roles for RBAC |
| `JTI` | `string` | Yes | Unique token ID (UUID) |
| `RegisteredClaims` | `jwt.RegisteredClaims` | Yes | Standard JWT claims (exp, iat, iss, aud, sub) |

---

### 4. TokenStore (Interface)

**Purpose**: Abstraction for token revocation storage.

```go
type TokenStore interface {
    // Revoke marks a token as revoked until its natural expiry
    Revoke(ctx context.Context, jti string, expiry time.Duration) error
    
    // IsRevoked checks if a token has been revoked
    IsRevoked(ctx context.Context, jti string) (bool, error)
    
    // Close cleans up resources
    Close() error
}
```

**Implementations**:

#### 4.1 RedisTokenStore
```go
type RedisTokenStore struct {
    Client  *redis.Client     // Redis connection
    KeyPrefix string          // Key prefix for namespacing
}
```

**Storage Pattern**:
- Key: `token:revoked:{jti}`
- Value: `1`
- TTL: Token's remaining lifetime

---

### 5. RateLimiter

**Purpose**: Distributed rate limiting using token bucket algorithm.

```go
type RateLimiter struct {
    // Storage
    Redis           *redis.Client         // Distributed state store
    
    // Configuration
    Limit           int                   // Max requests per window
    Window          time.Duration         // Time window for limit
    KeyPrefix       string                // Key prefix (e.g., "rate_limit:")
    
    // Behavior
    BurstSize       int                   // Allow burst up to N requests
}
```

**Configuration Fields**:

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Redis` | `*redis.Client` | Required | Redis connection |
| `Limit` | `int` | 100 | Requests per window |
| `Window` | `time.Duration` | 1m | Time window |
| `KeyPrefix` | `string` | "rate_limit" | Redis key prefix |
| `BurstSize` | `int` | 10 | Burst allowance |

**Rate Limit Keys**:
- Key format: `{prefix}:{identifier}`
- Identifier: `{tenant_id}:{user_id}` or `{ip_address}`

---

### 6. ConnectionPoolConfig

**Purpose**: Database connection pool configuration.

```go
type ConnectionPoolConfig struct {
    // Pool sizing
    MaxOpenConns    int                   // Maximum open connections
    MaxIdleConns    int                   // Maximum idle connections
    
    // Timeouts
    ConnMaxLifetime time.Duration         // Max connection lifetime
    ConnMaxIdleTime time.Duration         // Max idle time before close
    
    // Health check
    HealthCheckInterval time.Duration     // Connection health check
}
```

**Service-Specific Defaults**:

| Service | MaxOpen | MaxIdle | Lifetime | IdleTime |
|---------|---------|---------|----------|----------|
| identity_service | 25 | 10 | 30m | 10m |
| journal_service | 50 | 20 | 30m | 10m |
| transaction_service | 30 | 15 | 30m | 10m |
| category_service | 15 | 5 | 30m | 10m |
| report_service | 20 | 10 | 30m | 10m |
| social_service | 20 | 10 | 30m | 10m |
| rate_service | 25 | 10 | 30m | 10m |

---

### 7. AuditLog

**Purpose**: Security event logging for compliance and monitoring.

```go
type AuditLog struct {
    // Identification
    ID              string                // Unique log entry ID
    Timestamp       time.Time             // Event timestamp
    
    // Actor information
    UserID          string                // Who performed the action
    TenantID        string                // Which tenant
    IPAddress       string                // Source IP
    UserAgent       string                // Client user agent
    
    // Action details
    Action          AuditAction           // Type of action
    Resource        string                // Resource being accessed
    ResourceID      string                // Specific resource ID
    
    // Outcome
    Status          AuditStatus           // SUCCESS or FAILURE
    ErrorMessage    string                // Error details if failed
    
    // Context
    Metadata        map[string]string     // Additional context
}
```

**AuditAction Enum**:
```go
type AuditAction string

const (
    ActionLogin           AuditAction = "LOGIN"
    ActionLogout          AuditAction = "LOGOUT"
    ActionTokenRefresh    AuditAction = "TOKEN_REFRESH"
    ActionTokenRevoke     AuditAction = "TOKEN_REVOKE"
    ActionAccessDenied    AuditAction = "ACCESS_DENIED"
    ActionDataAccess      AuditAction = "DATA_ACCESS"
    ActionDataModify      AuditAction = "DATA_MODIFY"
    ActionConfigChange    AuditAction = "CONFIG_CHANGE"
)
```

**AuditStatus Enum**:
```go
type AuditStatus string

const (
    StatusSuccess AuditStatus = "SUCCESS"
    StatusFailure AuditStatus = "FAILURE"
)
```

---

### 8. TenantContext

**Purpose**: Secure multi-tenant context management.

```go
type TenantContext struct {
    TenantID        string                // Current tenant ID
    UserID          string                // Current user ID
    Roles           []string              // User roles
    Permissions     []string              // Effective permissions
    
    // Security
    IsAuthenticated bool                  // Auth status
    AuthMethod      string                // "jwt" or "api_key"
}
```

**Context Keys** (for request context):
```go
const (
    TenantIDKey     contextKey = "tenant_id"
    UserIDKey       contextKey = "user_id"
    ClaimsKey       contextKey = "claims"
    RequestIDKey    contextKey = "request_id"
)
```

---

## Supporting Types

### 9. SecurityConfig

**Purpose**: Centralized security configuration.

```go
type SecurityConfig struct {
    // JWT
    JWTSecret            string        // From environment variable
    JWTAccessTokenTTL    time.Duration
    JWTRefreshTokenTTL   time.Duration
    JWTIssuer            string
    JWTAudience          string
    
    // Rate Limiting
    RateLimitEnabled     bool
    RateLimitRequests    int
    RateLimitWindow      time.Duration
    
    // CORS
    CORSAllowedOrigins   []string
    CORSAllowedMethods   []string
    CORSAllowedHeaders   []string
    CORSAllowCredentials bool
    
    // Database
    DBMaxOpenConns       int
    DBMaxIdleConns       int
    DBConnMaxLifetime    time.Duration
    
    // Audit
    AuditEnabled         bool
    AuditLogLevel        string
}
```

---

### 10. ValidationResult

**Purpose**: Standard validation result for security checks.

```go
type ValidationResult struct {
    Valid       bool
    ErrorCode   string
    ErrorMessage string
    Details     map[string]interface{}
}
```

---

## Entity Relationships

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│  AuthInterceptor│────▶│   JWTManager    │────▶│  TokenStore     │
└─────────────────┘     └─────────────────┘     └─────────────────┘
         │                       │
         │              ┌────────┴────────┐
         │              │                 │
         ▼              ▼                 ▼
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│  TenantContext  │  │     Claims      │  │  AuditLogger    │
└─────────────────┘  └─────────────────┘  └─────────────────┘
         │                                              │
         │              ┌─────────────────┐             │
         └─────────────▶│  RateLimiter    │◀────────────┘
                        └─────────────────┘
                                 │
                        ┌────────┴────────┐
                        ▼                 ▼
               ┌─────────────────┐  ┌─────────────────┐
               │ ConnectionPool  │  │ SecurityConfig  │
               └─────────────────┘  └─────────────────┘
```

---

## Data Flow

### Authentication Flow

1. **Request arrives** at gRPC interceptor
2. **Extract JWT** from metadata
3. **Validate token** with JWTManager
4. **Check revocation** in TokenStore
5. **Parse claims** into TenantContext
6. **Add to context** for downstream handlers
7. **Audit log** the access attempt

### Rate Limiting Flow

1. **Request arrives** at interceptor
2. **Generate key** from tenant_id + user_id
3. **Check limit** in Redis
4. **Allow/Deny** based on token bucket
5. **Audit log** if denied

---

## Storage Requirements

### Redis (for shared state)

**Token Revocation**:
- Key pattern: `token:revoked:{jti}`
- Value: `1`
- TTL: Token remaining lifetime
- Expected size: ~1KB per revoked token

**Rate Limiting**:
- Key pattern: `rate_limit:{identifier}`
- Value: Counter + timestamp
- TTL: Window duration
- Expected size: ~100 bytes per key

### PostgreSQL (for audit logs)

**audit_logs table**:
```sql
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    ip_address INET,
    user_agent TEXT,
    action VARCHAR(50) NOT NULL,
    resource VARCHAR(100),
    resource_id UUID,
    status VARCHAR(20) NOT NULL,
    error_message TEXT,
    metadata JSONB,
    
    INDEX idx_timestamp (timestamp),
    INDEX idx_tenant_user (tenant_id, user_id),
    INDEX idx_action (action)
);
```

---

## Validation Rules

### JWT Validation
- [ ] Signature is valid
- [ ] Token not expired
- [ ] Issuer matches expected
- [ ] Audience matches expected
- [ ] Token not revoked (JTI check)
- [ ] Required claims present

### Rate Limit Validation
- [ ] Within burst allowance OR
- [ ] Within sustained rate limit
- [ ] Key format is valid

### Tenant Context Validation
- [ ] TenantID is valid UUID
- [ ] UserID is valid UUID
- [ ] User has access to tenant
- [ ] Required permissions present

---

## Security Considerations

### Secrets Management
- JWT secrets must be loaded from environment variables
- Never commit secrets to version control
- Rotate secrets regularly (90-day recommendation)
- Use different secrets for different environments

### Token Storage
- Revoked tokens stored in Redis with TTL
- TTL matches token expiration
- Automatic cleanup prevents storage bloat

### Audit Logging
- Log all authentication attempts (success and failure)
- Log all authorization failures
- Log configuration changes
- Encrypt sensitive fields if required by compliance

### Data Isolation
- All queries must include tenant_id filter
- Validate tenant_id format before query construction
- Use parameterized queries exclusively
- Never trust user input

---

## Migration Notes

### Existing Data
- No migration needed for new security entities
- Existing JWT tokens will continue to work (backward compatible)
- Token revocation is opt-in until explicitly implemented

### Rollback Plan
- All security changes are backward compatible
- Can disable auth interceptor via configuration
- Rate limiting can be bypassed with config flag
- Old code patterns continue to work

---

## Next Steps

1. **API Contracts**: Define gRPC/HTTP contracts for auth endpoints
2. **Implementation**: Create tasks for each security entity
3. **Testing**: Define security test cases
4. **Documentation**: Create deployment and operations guide


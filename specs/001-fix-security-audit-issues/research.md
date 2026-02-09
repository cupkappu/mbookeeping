# Security Fixes Research

**Feature**: Fix Security Audit Issues  
**Date**: 2026-02-09  
**Branch**: 001-fix-security-audit-issues

---

## Research Summary

This document consolidates best practices for fixing the 60+ security issues identified in the audit across 7 Go microservices.

---

## 1. gRPC Authentication Interceptors

### Decision
Implement a unified `AuthInterceptor` that can be used across all gRPC services.

### Rationale
- Centralized authentication logic reduces code duplication
- Interceptors are the standard way to handle cross-cutting concerns in gRPC
- Supports both unary and streaming RPCs
- Allows for public method exemptions

### Implementation Pattern
```go
// AuthInterceptor validates JWT tokens for gRPC calls
type AuthInterceptor struct {
    jwtManager      *auth.JWTManager
    publicMethods   map[string]bool
}

func (i *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
    return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
        // Skip auth for public methods
        if i.publicMethods[info.FullMethod] {
            return handler(ctx, req)
        }
        
        // Extract and validate JWT from metadata
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "metadata is not provided")
        }
        
        token := md.Get("authorization")
        claims, err := i.jwtManager.Validate(token[0])
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid token")
        }
        
        // Add claims to context
        ctx = context.WithValue(ctx, ClaimsKey, claims)
        return handler(ctx, req)
    }
}
```

### Server Setup
```go
grpcServer := grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        loggingInterceptor,
        authInterceptor.Unary(),  // Add auth interceptor
    ),
)
```

### Alternatives Considered
- **Per-method auth**: Too error-prone, easy to forget
- **API Gateway auth**: Adds complexity, requires another hop
- **Service mesh (Istio)**: Overkill for current scale

---

## 2. SQL Injection Prevention

### Decision
Replace all `fmt.Sprintf` SQL construction with parameterized queries using `?` placeholders.

### Rationale
- Parameterized queries are the gold standard for SQL injection prevention
- Go's `database/sql` package natively supports parameterized queries
- Separates code from data, preventing malicious input execution

### Vulnerable Pattern (TO FIX)
```go
// VULNERABLE - DO NOT USE
conditions = append(conditions, fmt.Sprintf("tenant_id = '%s'", r.tenantID))
query := fmt.Sprintf("SELECT * FROM accounts WHERE %s", strings.Join(conditions, " AND "))
```

### Secure Pattern
```go
// SECURE - Use this pattern
args := []interface{}{tenantID}
query := "SELECT * FROM accounts WHERE tenant_id = ?"

if filter.Type != "" {
    query += " AND type = ?"
    args = append(args, filter.Type)
}

rows, err := db.Query(query, args...)
```

### Special Considerations for ClickHouse
- ClickHouse uses `?` placeholders for prepared statements
- For dynamic table names (multi-tenant), use strict validation:
```go
// Validate tenantID format before using in table name
if !isValidTenantID(tenantID) {
    return nil, fmt.Errorf("invalid tenant ID format")
}
tableName := fmt.Sprintf("tenants_%s.journal_entries", tenantID)
```

### Alternatives Considered
- **ORM (GORM)**: Would require major refactoring, not justified for fixes
- **Query builders (Squirrel)**: Still vulnerable if not used correctly
- **String sanitization**: Not reliable, can be bypassed

---

## 3. Graceful Shutdown Implementation

### Decision
Implement coordinated graceful shutdown for both HTTP and gRPC servers using `errgroup` for synchronization.

### Rationale
- Ensures in-flight requests complete before shutdown
- Prevents data corruption from interrupted operations
- Required for zero-downtime deployments
- Kubernetes expects graceful shutdown handling

### Implementation Pattern
```go
func main() {
    // Create servers
    httpServer := &http.Server{Addr: ":8080", Handler: mux}
    grpcServer := grpc.NewServer()
    
    // Setup errgroup for coordinated shutdown
    g, ctx := errgroup.WithContext(context.Background())
    
    // Start HTTP server
    g.Go(func() error {
        return httpServer.ListenAndServe()
    })
    
    // Start gRPC server
    g.Go(func() error {
        return grpcServer.Serve(grpcListener)
    })
    
    // Wait for interrupt signal
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    <-sigChan
    log.Println("Shutting down gracefully...")
    
    // Shutdown with timeout
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    // Graceful stop both servers
    g.Go(func() error {
        httpServer.Shutdown(shutdownCtx)
        return nil
    })
    
    g.Go(func() error {
        grpcServer.GracefulStop()
        return nil
    })
    
    if err := g.Wait(); err != nil {
        log.Printf("Shutdown error: %v", err)
    }
}
```

### Key Points
- Use `server.Shutdown(ctx)` for HTTP servers
- Use `server.GracefulStop()` for gRPC servers
- Set reasonable timeout (30s recommended for Kubernetes)
- Handle both SIGINT and SIGTERM

### Alternatives Considered
- **Separate goroutines without coordination**: Risk of race conditions
- **Forceful stop only**: Loses in-flight requests
- **Longer timeout**: May delay deployment too much

---

## 4. Database Connection Pool Configuration

### Decision
Configure connection pools with appropriate limits for each service's workload.

### Rationale
- Prevents connection exhaustion
- Improves performance through connection reuse
- Protects database from overload
- Enables proper resource cleanup

### Recommended Configuration
```go
func NewDBConnection(dsn string) (*sql.DB, error) {
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }
    
    // Connection pool settings
    db.SetMaxOpenConns(25)          // Maximum open connections
    db.SetMaxIdleConns(10)          // Maximum idle connections
    db.SetConnMaxLifetime(30 * time.Minute)  // Connection lifetime
    db.SetConnMaxIdleTime(10 * time.Minute)  // Idle timeout
    
    // Verify connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := db.PingContext(ctx); err != nil {
        return nil, err
    }
    
    return db, nil
}
```

### Per-Service Recommendations
| Service | MaxOpenConns | MaxIdleConns | Reason |
|---------|-------------|-------------|--------|
| identity_service | 25 | 10 | Moderate auth load |
| journal_service | 50 | 20 | High transaction volume |
| transaction_service | 30 | 15 | Medium load |
| category_service | 15 | 5 | Low volume |
| report_service | 20 | 10 | Analytical queries |

### Alternatives Considered
- **Unlimited connections**: Risk of database overload
- **Single connection**: Poor performance under load
- **External connection pooler (PgBouncer)**: Adds complexity

---

## 5. JWT Security Enhancements

### Decision
Implement comprehensive JWT validation with token revocation support.

### Rationale
- Current implementation lacks JTI (token ID) for revocation
- No audience validation allows token reuse across services
- Missing key rotation mechanism
- Weak default secrets in config files

### Enhanced JWT Implementation
```go
type Claims struct {
    UserID   string `json:"user_id"`
    TenantID string `json:"tenant_id"`
    Email    string `json:"email"`
    JTI      string `json:"jti"`           // Token ID for revocation
    jwt.RegisteredClaims
}

func (s *JWTService) GenerateToken(userID, tenantID, email string) (string, error) {
    jti := uuid.New().String()
    
    claims := &Claims{
        UserID:   userID,
        TenantID: tenantID,
        Email:    email,
        JTI:      jti,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
            Issuer:    "identity_service",
            Subject:   userID,
            Audience:  jwt.ClaimStrings{"accounting_services"}, // Audience validation
            ID:        jti,
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(s.secret)
}

func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, ErrInvalidToken
        }
        return s.secret, nil
    }, jwt.WithValidAudience("accounting_services"))
    
    if err != nil {
        return nil, err
    }
    
    claims := token.Claims.(*Claims)
    
    // Check revocation
    if s.tokenStore.IsRevoked(claims.JTI) {
        return nil, ErrTokenRevoked
    }
    
    return claims, nil
}
```

### Token Revocation Store
```go
// Redis-based token blacklist
type TokenStore interface {
    Revoke(jti string, expiry time.Duration) error
    IsRevoked(jti string) bool
}
```

### Alternatives Considered
- **Short-lived tokens only**: Still need revocation for security incidents
- **Database session**: Adds state to stateless architecture
- **OAuth2 provider**: Overkill for internal services

---

## 6. Error Handling Improvements

### Decision
Fix all ignored errors and implement proper error wrapping with context.

### Rationale
- Ignored errors hide bugs and security issues
- Proper error handling enables debugging
- Context helps identify error sources

### Pattern to Fix
```go
// BAD - Error ignored
logger, _ := zap.NewProduction()
```

### Secure Pattern
```go
// GOOD - Error handled
logger, err := zap.NewProduction()
if err != nil {
    log.Fatalf("Failed to initialize logger: %v", err)
}
```

### Error Wrapping
```go
// Add context to errors
if err := s.entryRepo.CreateEntry(ctx, entry); err != nil {
    return nil, fmt.Errorf("failed to create journal entry: %w", err)
}
```

---

## 7. Safe Type Assertions

### Decision
Replace all unsafe type assertions with safe `value, ok` pattern.

### Rationale
- Prevents runtime panics
- Allows graceful error handling
- Required for production stability

### Vulnerable Pattern
```go
// PANIC if value is nil or wrong type
tenantID := r.Context().Value("tenant_id").(uuid.UUID)
```

### Safe Pattern
```go
// Safe type assertion
tenantIDVal := r.Context().Value("tenant_id")
if tenantIDVal == nil {
    return nil, fmt.Errorf("tenant_id not found in context")
}

tenantID, ok := tenantIDVal.(uuid.UUID)
if !ok {
    return nil, fmt.Errorf("tenant_id has invalid type")
}
```

### Helper Function
```go
func GetTenantIDFromContext(ctx context.Context) (uuid.UUID, error) {
    val := ctx.Value(TenantIDKey)
    if val == nil {
        return uuid.Nil, fmt.Errorf("tenant_id not found in context")
    }
    
    tenantID, ok := val.(uuid.UUID)
    if !ok {
        return uuid.Nil, fmt.Errorf("tenant_id has invalid type: %T", val)
    }
    
    return tenantID, nil
}
```

---

## 8. CORS Configuration

### Decision
Replace wildcard CORS with explicit allowed origins configuration.

### Rationale
- Wildcard `*` allows any website to call the API
- Enables CSRF attacks in certain scenarios
- Production should explicitly whitelist domains

### Implementation
```go
// Development
allowedOrigins := []string{
    "http://localhost:3000",
    "http://localhost:8080",
}

// Production (from config)
allowedOrigins := cfg.CORS.AllowedOrigins

handler := cors.New(cors.Options{
    AllowedOrigins:   allowedOrigins,
    AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowedHeaders:   []string{"Content-Type", "Authorization", "X-API-Key"},
    AllowCredentials: true,
    MaxAge:          86400,
})
```

---

## 9. Rate Limiting

### Decision
Implement token bucket rate limiter using Redis for distributed state.

### Rationale
- Prevents brute force attacks
- Protects against DDoS
- Enables fair resource usage
- Required for auth endpoints

### Implementation Pattern
```go
type RateLimiter struct {
    redis   *redis.Client
    limit   int           // requests per window
    window  time.Duration // time window
}

func (r *RateLimiter) Allow(ctx context.Context, key string) bool {
    luaScript := `
        local key = KEYS[1]
        local limit = tonumber(ARGV[1])
        local window = tonumber(ARGV[2])
        
        local current = redis.call("GET", key)
        if current == false then
            redis.call("SET", key, 1, "EX", window)
            return 1
        end
        
        current = tonumber(current)
        if current < limit then
            redis.call("INCR", key)
            return 1
        end
        
        return 0
    `
    
    result, err := r.redis.Eval(ctx, luaScript, []string{key}, r.limit, r.window.Seconds()).Result()
    if err != nil {
        return false // Fail closed
    }
    
    return result.(int64) == 1
}
```

---

## 10. Data Consistency (ClickHouse Transactions)

### Decision
Implement application-level transaction coordination for ClickHouse.

### Rationale
- ClickHouse has limited transaction support
- Need atomicity for entry + lines creation
- Compensating transaction pattern for rollback

### Implementation Pattern
```go
type JournalEntryService struct {
    entryRepo  EntryRepository
    lineRepo   LineRepository
}

func (s *JournalEntryService) Create(ctx context.Context, tenantID string, input CreateJournalEntryInput) (*JournalEntry, error) {
    // Pre-validation
    if err := s.validateInput(input); err != nil {
        return nil, err
    }
    
    entry := &JournalEntry{
        ID:        uuid.New().String(),
        TenantID:  tenantID,
        Date:      input.Date,
        Status:    StatusDraft,
        CreatedAt: time.Now(),
    }
    
    // Create entry first
    if err := s.entryRepo.CreateEntry(ctx, entry); err != nil {
        return nil, fmt.Errorf("failed to create entry: %w", err)
    }
    
    // Create lines with rollback on failure
    lines := make([]*JournalLine, 0, len(input.Lines))
    for _, lineInput := range input.Lines {
        line := &JournalLine{
            ID:        uuid.New().String(),
            EntryID:   entry.ID,
            TenantID:  tenantID,
            AccountID: lineInput.AccountID,
            Direction: lineInput.Direction,
            Amount:    lineInput.Amount,
            Currency:  lineInput.Currency,
        }
        
        if err := s.lineRepo.CreateLine(ctx, line); err != nil {
            // Compensating action: delete entry
            if delErr := s.entryRepo.DeleteEntry(ctx, entry.ID); delErr != nil {
                log.Printf("Failed to rollback entry after line creation failure: %v", delErr)
            }
            return nil, fmt.Errorf("failed to create line: %w", err)
        }
        lines = append(lines, line)
    }
    
    entry.Lines = lines
    return entry, nil
}
```

---

## 11. Concurrency Fix (Race Condition)

### Decision
Implement optimistic locking for account balance updates.

### Rationale
- Prevents balance corruption from concurrent updates
- No database-level locks needed
- Version field enables conflict detection

### Implementation Pattern
```go
// Add version field to Account model
type Account struct {
    ID        string
    TenantID  string
    Balance   decimal.Decimal
    Version   int64  // For optimistic locking
    UpdatedAt time.Time
}

func (s *JournalEntryService) updateAccountBalance(ctx context.Context, accountID string, amount decimal.Decimal) error {
    for retries := 0; retries < 3; retries++ {
        account, err := s.accountRepo.GetByID(ctx, accountID)
        if err != nil {
            return err
        }
        
        newBalance := account.Balance.Add(amount)
        newVersion := account.Version + 1
        
        // Update with version check
        err = s.accountRepo.UpdateBalance(ctx, accountID, newBalance, account.Version, newVersion)
        if err == nil {
            return nil // Success
        }
        
        // Check if it's a version conflict
        if errors.Is(err, ErrVersionConflict) {
            continue // Retry
        }
        return err
    }
    
    return fmt.Errorf("failed to update balance after max retries")
}

// Repository method
func (r *AccountRepository) UpdateBalance(ctx context.Context, accountID string, newBalance decimal.Decimal, oldVersion, newVersion int64) error {
    query := `
        UPDATE accounts 
        SET balance = ?, version = ?, updated_at = ?
        WHERE id = ? AND version = ?
    `
    result, err := r.db.ExecContext(ctx, query, newBalance, newVersion, time.Now(), accountID, oldVersion)
    if err != nil {
        return err
    }
    
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return ErrVersionConflict
    }
    
    return nil
}
```

---

## 12. Sensitive Data in Logs

### Decision
Implement structured logging with automatic sanitization of sensitive fields.

### Rationale
- Prevents accidental credential exposure
- Required for compliance (PCI-DSS, etc.)
- Easier to audit and monitor

### Implementation Pattern
```go
// Sanitize sensitive data before logging
func sanitizeForLogging(data map[string]interface{}) map[string]interface{} {
    sensitiveFields := []string{"password", "token", "secret", "api_key", "authorization"}
    
    sanitized := make(map[string]interface{})
    for k, v := range data {
        lowerK := strings.ToLower(k)
        isSensitive := false
        for _, field := range sensitiveFields {
            if strings.Contains(lowerK, field) {
                isSensitive = true
                break
            }
        }
        
        if isSensitive {
            sanitized[k] = "[REDACTED]"
        } else {
            sanitized[k] = v
        }
    }
    
    return sanitized
}

// Usage in handler
func (h *Handler) HandleRequest(w http.ResponseWriter, r *http.Request) {
    logger.Info("Request received",
        zap.Any("headers", sanitizeForLogging(getHeadersMap(r))),
    )
}
```

---

## Summary of Decisions

| Issue | Decision | Key Implementation |
|-------|----------|-------------------|
| gRPC Auth | Unified interceptor | `AuthInterceptor` with JWT validation |
| SQL Injection | Parameterized queries | Replace `fmt.Sprintf` with `?` placeholders |
| Graceful Shutdown | errgroup coordination | `Shutdown()` + `GracefulStop()` with timeout |
| Connection Pool | Configured pools | 25 max open, 10 max idle, 30min lifetime |
| JWT Security | JTI + revocation | UUID token ID + Redis blacklist |
| Error Handling | Proper error checks | No `_ =` patterns, wrap with context |
| Type Assertions | Safe pattern | `value, ok :=` with nil checks |
| CORS | Explicit origins | Config-based allowed origins |
| Rate Limiting | Token bucket | Redis-based distributed limiter |
| Data Consistency | Compensating tx | Application-level rollback |
| Race Conditions | Optimistic locking | Version field + retry |
| Sensitive Logs | Sanitization | Auto-redact sensitive fields |

---

## Next Steps

1. Create data model for security entities (AuthInterceptor, RateLimiter, etc.)
2. Define API contracts for authentication and rate limiting
3. Create quickstart guide for secure deployment
4. Generate implementation tasks


# Quickstart: Secure Deployment Guide

**Feature**: Fix Security Audit Issues  
**Date**: 2026-02-09  
**Branch**: 001-fix-security-audit-issues

---

## Overview

This guide provides step-by-step instructions for deploying the security-hardened microservices. After applying the security fixes, follow this guide to configure and deploy services securely.

---

## Prerequisites

- [ ] All 7 microservices updated with security patches
- [ ] Redis 6.0+ available (for token revocation and rate limiting)
- [ ] PostgreSQL 13+ (existing requirement)
- [ ] ClickHouse 22.8+ (existing requirement)
- [ ] Environment variables configured (see below)
- [ ] TLS certificates (for production)

---

## Environment Configuration

### Required Environment Variables

Create a `.env` file for each service or use your secrets management system:

```bash
# ================================
# JWT Configuration (All Services)
# ================================
JWT_SECRET=your-super-secret-jwt-key-min-32-chars
JWT_ACCESS_TOKEN_TTL=24h
JWT_REFRESH_TOKEN_TTL=168h  # 7 days
JWT_ISSUER=identity_service
JWT_AUDIENCE=accounting_services

# ================================
# Database Configuration
# ================================
# PostgreSQL (identity, transaction, social, category, report)
DB_HOST=postgres.example.com
DB_PORT=5432
DB_USER=app_user
DB_PASSWORD=strong-random-password
DB_NAME=accounting
DB_SSL_MODE=require

# Connection Pool Settings
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=10
DB_CONN_MAX_LIFETIME=30m

# ClickHouse (journal service)
CLICKHOUSE_HOST=clickhouse.example.com
CLICKHOUSE_PORT=9000
CLICKHOUSE_USER=app_user
CLICKHOUSE_PASSWORD=strong-random-password
CLICKHOUSE_DATABASE=accounting
CLICKHOUSE_MAX_OPEN_CONNS=50
CLICKHOUSE_MAX_IDLE_CONNS=20

# ================================
# Redis Configuration (All Services)
# ================================
REDIS_HOST=redis.example.com
REDIS_PORT=6379
REDIS_PASSWORD=redis-strong-password
REDIS_DB=0

# ================================
# Rate Limiting
# ================================
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1m

# ================================
# CORS Configuration
# ================================
# Production (comma-separated)
CORS_ALLOWED_ORIGINS=https://app.example.com,https://admin.example.com

# Development (use with caution)
# CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080

# ================================
# Security Settings
# ================================
BCRYPT_COST=12  # Minimum 10, recommended 12+
AUDIT_LOG_ENABLED=true
AUDIT_LOG_LEVEL=info  # debug, info, warn, error

# ================================
# Service-Specific Settings
# ================================
# Identity Service
IDENTITY_SERVICE_GRPC_PORT=50052
IDENTITY_SERVICE_HTTP_PORT=8080

# Journal Service
JOURNAL_SERVICE_GRPC_PORT=50051
JOURNAL_SERVICE_HTTP_PORT=8080
JOURNAL_SERVICE_JWT_SECRET=same-as-global-jwt-secret

# Rate Service
RATE_SERVICE_GRPC_PORT=50051
RATE_SERVICE_HTTP_PORT=8080
RATE_SERVICE_REDIS_KEY_PREFIX=rate

# Transaction Service
TRANSACTION_SERVICE_GRPC_PORT=50053

# Social Service
SOCIAL_SERVICE_GRPC_PORT=50054
SOCIAL_SERVICE_HTTP_PORT=8080

# Category Service
CATEGORY_SERVICE_HTTP_PORT=8080

# Report Service
REPORT_SERVICE_HTTP_PORT=8080
```

### Generating Secure Secrets

```bash
# Generate JWT secret (min 32 bytes)
openssl rand -base64 32

# Generate database passwords
openssl rand -base64 24

# Generate Redis password
openssl rand -base64 24
```

---

## Deployment Steps

### Step 1: Database Migrations

Run migrations for audit log tables:

```bash
# Connect to PostgreSQL
psql -h $DB_HOST -U $DB_USER -d $DB_NAME

# Create audit_logs table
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
    metadata JSONB
);

-- Create indexes
CREATE INDEX idx_audit_timestamp ON audit_logs(timestamp);
CREATE INDEX idx_audit_tenant_user ON audit_logs(tenant_id, user_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
```

### Step 2: Redis Setup

```bash
# Connect to Redis
redis-cli -h $REDIS_HOST -a $REDIS_PASSWORD

# Test connection
PING

# The application will automatically create keys for:
# - token:revoked:{jti}  (token revocation)
# - rate_limit:{key}     (rate limiting)
```

### Step 3: Service Deployment Order

Deploy services in this order to minimize downtime:

```bash
# 1. Identity Service (auth provider)
docker-compose up -d identity_service

# Wait for health check
curl -f http://localhost:8080/health || sleep 5

# 2. Journal Service (core business logic)
docker-compose up -d journal_service

# 3. Rate Service (external data)
docker-compose up -d rate_service

# 4. Transaction Service
docker-compose up -d transaction_service

# 5. Social Service
docker-compose up -d social_service

# 6. Category Service
docker-compose up -d category_service

# 7. Report Service
docker-compose up -d report_service
```

### Step 4: Verify Security Configuration

```bash
# Check JWT configuration (should not use default)
curl http://localhost:8080/health/security | jq

# Expected response:
# {
#   "status": "healthy",
#   "components": {
#     "jwt_service": "healthy",
#     "token_store": "healthy",
#     "rate_limiter": "healthy",
#     "audit_logger": "healthy"
#   }
# }
```

---

## Security Verification

### Test 1: SQL Injection Prevention

```bash
# Attempt SQL injection (should fail with 400)
curl -X POST http://localhost:8080/graphql \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "query": "query { accounts(tenant_id: \"' OR '1'='1\") { id } }"
  }'

# Should return error, not data
```

### Test 2: gRPC Authentication

```bash
# Try unauthenticated gRPC call (should fail)
grpcurl -plaintext localhost:50052 list

# Should return: "code = Unauthenticated"

# Try authenticated call (should succeed)
grpcurl -plaintext \
  -H "Authorization: Bearer $VALID_TOKEN" \
  localhost:50052 \
  journal.JournalService/ListJournalEntries
```

### Test 3: Rate Limiting

```bash
# Send 101 requests quickly (should hit limit)
for i in {1..101}; do
  curl -s -o /dev/null -w "%{http_code}\n" \
    http://localhost:8080/auth/login \
    -X POST \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","password":"test"}'
done

# Last request should return 429 (Too Many Requests)
```

### Test 4: Token Revocation

```bash
# Login and get token
TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}' \
  | jq -r '.data.access_token')

# Revoke token
curl -X POST http://localhost:8080/security/tokens/revoke \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"jti":"extract-from-token"}'

# Try using revoked token (should fail)
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/protected-endpoint

# Should return 401 Unauthorized
```

### Test 5: Graceful Shutdown

```bash
# Start a long request
 curl http://localhost:8080/slow-endpoint &
REQUEST_PID=$!

# Send SIGTERM to service
kill -TERM $SERVICE_PID

# Request should complete successfully
wait $REQUEST_PID
echo "Request completed gracefully"

# Service should exit cleanly
```

---

## Configuration Files

### Docker Compose (Production)

```yaml
version: '3.8'

services:
  identity_service:
    build: ./identity_service
    environment:
      - JWT_SECRET=${JWT_SECRET}
      - DB_PASSWORD=${DB_PASSWORD}
      - REDIS_PASSWORD=${REDIS_PASSWORD}
      - RATE_LIMIT_ENABLED=true
      - CORS_ALLOWED_ORIGINS=${CORS_ALLOWED_ORIGINS}
    ports:
      - "8080:8080"
      - "50052:50052"
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    restart: unless-stopped
    deploy:
      resources:
        limits:
          cpus: '1.0'
          memory: 512M

  # Add other services similarly...

  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD}
    volumes:
      - redis_data:/data
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_PASSWORD=${DB_PASSWORD}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  redis_data:
  postgres_data:
```

### Kubernetes Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: identity-service
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    spec:
      containers:
        - name: identity-service
          image: accounting/identity-service:latest
          ports:
            - containerPort: 8080
            - containerPort: 50052
          env:
            - name: JWT_SECRET
              valueFrom:
                secretKeyRef:
                  name: jwt-secret
                  key: secret
            - name: DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: db-credentials
                  key: password
          resources:
            requests:
              memory: "256Mi"
              cpu: "250m"
            limits:
              memory: "512Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 30
            periodSeconds: 10
          readinessProbe:
            httpGet:
              path: /health/ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
          lifecycle:
            preStop:
              exec:
                command: ["/bin/sh", "-c", "sleep 10"]
      terminationGracePeriodSeconds: 60
```

---

## Monitoring & Alerting

### Key Metrics

```yaml
# Prometheus scraping
scrape_configs:
  - job_name: 'microservices'
    static_configs:
      - targets:
        - 'identity_service:8080'
        - 'journal_service:8080'
        - 'rate_service:8080'
        - 'transaction_service:8080'
        - 'social_service:8080'
        - 'category_service:8080'
        - 'report_service:8080'
    metrics_path: /metrics
```

### Alert Rules

```yaml
# AlertManager rules
groups:
  - name: security
    rules:
      - alert: HighRateLimitHits
        expr: rate(rate_limit_hits_total[5m]) > 100
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: High rate limit hits detected

      - alert: AuthenticationFailures
        expr: rate(auth_failures_total[5m]) > 50
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: Possible brute force attack

      - alert: TokenRevocationsHigh
        expr: rate(token_revocations_total[1h]) > 100
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: Unusual token revocation activity
```

---

## Rollback Plan

If issues occur after deployment:

```bash
# 1. Identify affected service
kubectl get pods

# 2. Check logs
kubectl logs -f deployment/identity-service

# 3. Rollback to previous version
kubectl rollout undo deployment/identity-service

# 4. Verify rollback
kubectl rollout status deployment/identity-service

# 5. Disable security features if needed (emergency)
kubectl set env deployment/identity-service \
  RATE_LIMIT_ENABLED=false \
  AUTH_INTERCEPTOR_ENABLED=false
```

---

## Troubleshooting

### Issue: Service fails to start

**Check**: JWT_SECRET is set and not using default value
```bash
kubectl get secret jwt-secret -o yaml
```

### Issue: gRPC calls fail with "Unauthenticated"

**Check**: Token format and auth interceptor is enabled
```bash
# Verify token is being passed correctly
grpcurl -v -plaintext -H "Authorization: Bearer $TOKEN" \
  localhost:50052 list
```

### Issue: Rate limiting too aggressive

**Adjust**: Increase limits temporarily
```bash
kubectl set env deployment/identity_service \
  RATE_LIMIT_REQUESTS=200
```

### Issue: Database connection errors

**Check**: Connection pool settings and database availability
```bash
# Check pool status
curl http://localhost:8080/metrics | grep db_pool
```

---

## Security Checklist

Before going to production, verify:

- [ ] All environment variables set (no defaults)
- [ ] JWT_SECRET is strong (>32 chars, random)
- [ ] Database passwords are strong and unique
- [ ] Redis password is set
- [ ] TLS certificates configured
- [ ] CORS origins explicitly set (no wildcards)
- [ ] Rate limiting enabled
- [ ] Audit logging enabled
- [ ] Graceful shutdown timeout configured
- [ ] Health checks implemented
- [ ] Monitoring and alerting configured
- [ ] Rollback procedure tested
- [ ] Penetration testing completed

---

## Support

For issues or questions:
- Security Team: security@example.com
- DevOps Team: devops@example.com
- Documentation: [Internal Wiki](https://wiki.example.com)


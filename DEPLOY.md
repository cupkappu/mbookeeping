# mbookeeping Deployment Guide

## Docker Compose

Validate and start the local stack from the repository root:

```bash
docker compose config >/dev/null
docker compose up -d --build
docker compose ps
```

The root compose file mounts the repo configs for `rate_service`, `journal_service`, `identity_service`, `transaction_service`, `social_service`, `category_service`, and `report_service`, so local config edits are picked up without rebuilding images.

### Published host ports

By default, all published ports bind to `127.0.0.1` only.
Override any published port via the corresponding `*_PORT_MAPPING` environment variable in [`docker-compose.yaml`](/Users/kifuko/dev/mbookeeping/docker-compose.yaml) if you intentionally need LAN exposure.

| Service | Host ports | Notes |
|---------|------------|-------|
| `frontend` | `3000` | Next.js UI |
| `rate_service` | `8080`, `50051` | REST + gRPC |
| `journal_service` | `8081`, `50052` | GraphQL + gRPC |
| `identity_service` | `8082`, `50053` | REST + gRPC |
| `social_service` | `8083`, `50054` | REST + gRPC |
| `category_service` | `8084` | Container listens on `8080` |
| `report_service` | `8085` | Container listens on `8086` |
| `transaction_service` | `8086`, `50056` | Host gRPC `50056` maps to container `50053` |
| `admin_service` | `8087`, `50057` | Host gRPC `50057` maps to container `50056` |
| `postgres` | `5432` | Shared PostgreSQL |
| `redis` | `6379` | Rate cache |
| `clickhouse` | `8123`, `9000` | Journal storage |

### Health checks

```bash
curl http://localhost:8080/health
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
curl http://localhost:8085/health
curl http://localhost:8086/health
curl http://localhost:8087/health
```

### Frontend routing

Open `http://localhost:3000`. The frontend proxies backend calls through its own `/api/*` rewrites. Container DNS names such as `identity_service` or `journal_service` are only valid inside the compose network, not from the host browser.

### Common operations

```bash
docker compose logs -f
docker compose logs -f transaction_service
docker compose down
docker compose down -v
```

## Helm

The chart lives in [`helm/mbookeeping`](helm/mbookeeping) and vendors Bitnami `postgresql`, `redis`, and `clickhouse` dependencies under `charts/`.

Prerequisites:

- Kubernetes 1.24+
- Helm 3.x
- Application images already built and reachable from the cluster

Example install:

```bash
helm install mbookeeping ./helm/mbookeeping \
  --namespace mbookeeping \
  --create-namespace \
  --set global.jwtSecret="replace-with-a-real-secret" \
  --set postgresql.auth.password="replace-with-a-real-postgres-password" \
  --set redis.auth.password="replace-with-a-real-redis-password" \
  --set clickhouse.auth.password="replace-with-a-real-clickhouse-password" \
  --set global.imageRegistry="ghcr.io/your-org"
```

If you need a private registry secret:

```bash
helm install mbookeeping ./helm/mbookeeping \
  --namespace mbookeeping \
  --create-namespace \
  --set global.jwtSecret="replace-with-a-real-secret" \
  --set postgresql.auth.password="replace-with-a-real-postgres-password" \
  --set redis.auth.password="replace-with-a-real-redis-password" \
  --set clickhouse.auth.password="replace-with-a-real-clickhouse-password" \
  --set global.imageRegistry="ghcr.io/your-org" \
  --set global.imagePullSecrets[0]=regcred
```

### Helm validation

```bash
docker run --rm -v "$PWD:/work" -w /work alpine/helm:3.14.4 lint ./helm/mbookeeping
docker run --rm -v "$PWD:/work" -w /work alpine/helm:3.14.4 template mbookeeping ./helm/mbookeeping >/tmp/mbookeeping-helm.yaml
```

When you render with `-f helm/mbookeeping/values-production.yaml`, the chart now fails fast if PostgreSQL, Redis, ClickHouse, or ingress host values are still left as placeholders.

### Current operational note

The Helm `db-migrations` hook is still a placeholder job. PostgreSQL-backed services currently create their tables on startup; if you need managed SQL migrations, add real migration commands before relying on the hook for schema rollout.

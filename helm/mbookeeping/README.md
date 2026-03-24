# mbookeeping Helm Chart

This Helm chart deploys the mbookeeping accounting/bookkeeping microservices platform on Kubernetes.

## Prerequisites

- Kubernetes 1.24+
- Helm 3.12+
- PV provisioner support in the underlying infrastructure (for persistent data)

## Dependencies

This chart depends on the following Bitnami charts:
- PostgreSQL 12.x (for relational data)
- Redis 18.x (for caching)
- ClickHouse 4.x (for journal entries)

Dependency archives are vendored under [`charts/`](/Users/kifuko/dev/mbookeeping/helm/mbookeeping/charts), so the chart can be rendered directly from the repo. To refresh them:

```bash
helm dependency build ./helm/mbookeeping
```

## Installation

### Install the chart

```bash
# Install with default values
helm install mbookeeping ./helm/mbookeeping

# Install with custom values
helm install mbookeeping ./helm/mbookeeping -f custom-values.yaml

# Install with specific namespace
helm install mbookeeping ./helm/mbookeeping --namespace mbookeeping --create-namespace
```

The chart does not build images for you. Before installing, either:

```bash
# Option 1: point values at images already available in your registry
helm install mbookeeping ./helm/mbookeeping \
  --set global.imageRegistry=ghcr.io/your-org \
  --set identityService.image.repository=mbookeeping/identity-service

# Option 2: build/load the `mbookeeping/*` images into your local cluster runtime
```

Service runtime configs are rendered as Kubernetes `Secret` objects rather than `ConfigMap` objects because they contain database/cache credentials.

The frontend chart values auto-wire server-side rewrite targets to in-cluster service DNS. Only set `frontend.env.AUTH_SERVICE_URL`, `frontend.env.TRANSACTION_SERVICE_URL`, `frontend.env.CATEGORY_SERVICE_URL`, `frontend.env.REPORT_SERVICE_URL`, `frontend.env.JOURNAL_SERVICE_URL`, or `frontend.env.RATE_SERVICE_URL` when you intentionally want to override that wiring. `frontend.env.NEXT_PUBLIC_API_URL` is left blank by default because it is browser-facing.

Default `values.yaml` is intentionally local-development oriented: it auto-generates the JWT secret when omitted and ships only local-only database/cache passwords. `values-production.yaml` is guarded so placeholder credentials and `example.com` ingress hosts fail at render time until you replace them.

### Required: Set JWT Secret

For production, you MUST control the JWT secret (do not rely on auto-generated secrets):

```bash
helm install mbookeeping ./helm/mbookeeping \
  --set global.jwtSecret="your-super-secret-jwt-key-minimum-32-chars"
```

Or create a secret manually:

```bash
kubectl create secret generic mbookeeping-jwt \
  --from-literal=secret="your-super-secret-jwt-key-minimum-32-chars"
```

## Configuration

### Global Parameters

| Parameter | Description | Default |
|-----------|-------------|---------|
| `global.jwtSecret` | JWT secret for service authentication (set explicitly for production; if empty, chart generates one and reuses via lookup) | `""` |
| `global.imageRegistry` | Docker image registry | `""` |
| `global.imagePullSecrets` | Image pull secret names shared by all workloads | `[]` |
| `global.environment` | Environment (development/production) | `development` |

### Database Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `postgresql.enabled` | Enable PostgreSQL | `true` |
| `postgresql.auth.password` | PostgreSQL password (dev-only default; replace for production) | `mbookeeping-dev-postgres-local-only` |
| `redis.enabled` | Enable Redis | `true` |
| `redis.auth.enabled` | Enable Redis auth | `true` |
| `redis.auth.password` | Redis password (dev-only default; replace for production) | `mbookeeping-dev-redis-local-only` |
| `clickhouse.enabled` | Enable ClickHouse | `true` |
| `clickhouse.auth.password` | ClickHouse password (dev-only default; replace for production) | `mbookeeping-dev-clickhouse-local-only` |

### Service Configuration

Each service can be configured individually. Example for rate service:

| Parameter | Description | Default |
|-----------|-------------|---------|
| `rateService.enabled` | Enable rate service | `true` |
| `rateService.replicaCount` | Number of replicas | `1` |
| `rateService.image.repository` | Image repository | `mbookeeping/rate-service` |
| `rateService.image.tag` | Image tag | `latest` |
| `rateService.resources.limits.cpu` | CPU limit | `500m` |
| `rateService.resources.limits.memory` | Memory limit | `512Mi` |

### Ingress Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `ingress.enabled` | Enable ingress | `false` |
| `ingress.className` | Ingress class name | `nginx` |
| `ingress.hosts[0].host` | Hostname | `mbookeeping.local` |

## Uninstallation

```bash
helm uninstall mbookeeping
```

To remove persistent volumes:

```bash
kubectl delete pvc -l app.kubernetes.io/instance=mbookeeping
```

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Kubernetes Cluster                              │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                           Ingress (Optional)                           │  │
│  │                     (mbookeeping.local:80/443)                        │  │
│  └────────────────────────┬──────────────────────────────────────────────┘  │
│                           │                                                 │
│  ┌────────────────────────▼──────────────────────────────────────────────┐  │
│  │                         Frontend (Next.js)                             │  │
│  │                         Port: 3000                                     │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                           │                                                 │
│  ┌────────────────────────┼──────────────────────────────────────────────┐  │
│  │                        │        Microservices (REST + gRPC)            │  │
│  │  ┌──────────────┬──────┴──────┬──────────────┬──────────────────────┐  │  │
│  │  │              │             │              │                      │  │  │
│  │  ▼              ▼             ▼              ▼                      ▼  │  │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────┐  │  │
│  │ │ Identity │ │   Rate   │ │  Journal │ │Transaction│ │    Social    │  │  │
│  │ │ :8082    │ │ :8080    │ │ :8081    │ │ :8086    │ │   :8083      │  │  │
│  │ │ :50053   │ │ :50051   │ │ :50052   │ │ :50053   │ │   :50054     │  │  │
│  │ └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────────┘  │  │
│  │                                                                       │  │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐                               │  │
│  │ │ Category │ │  Report  │ │  Admin   │                               │  │
│  │ │ :8080    │ │ :8086    │ │ :8080    │                               │  │
│  │ │          │ │          │ │ :50056   │                               │  │
│  │ └──────────┘ └──────────┘ └──────────┘                               │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                           │                                                 │
│  ┌────────────────────────┼──────────────────────────────────────────────┐  │
│  │                        ▼         Data Layer                            │  │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐                 │  │
│  │  │  PostgreSQL  │  │    Redis     │  │  ClickHouse  │                 │  │
│  │  │   :5432      │  │    :6379     │  │  :8123/:9000 │                 │  │
│  │  └──────────────┘  └──────────────┘  └──────────────┘                 │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Security Considerations

1. **JWT Secret**: Always set a strong JWT secret in production
2. **TLS**: Enable Ingress TLS for production deployments
3. **Network Policies**: Consider adding NetworkPolicies to restrict inter-service communication
4. **Container Defaults**: Application pods disable automatic service account token mounts and drop all Linux capabilities by default
5. **Credential Placeholders**: `values-production.yaml` contains explicit placeholder passwords for PostgreSQL, Redis, and ClickHouse; replace them before deploying
6. **Resource Limits**: Adjust resource limits based on your workload

## Troubleshooting

### Check pod status

```bash
kubectl get pods -l app.kubernetes.io/instance=mbookeeping
```

### View logs

```bash
# All services
kubectl logs -l app.kubernetes.io/instance=mbookeeping --all-containers

# Specific service
kubectl logs -l app.kubernetes.io/name=mbookeeping-rate-service
```

### Common Issues

**Pod stuck in Init state**: Check if dependencies (PostgreSQL, Redis, ClickHouse) are ready

```bash
kubectl get pods
kubectl describe pod <pod-name>
```

**Service connection issues**: Verify Secrets are correctly mounted

```bash
kubectl get secrets
kubectl describe secret <secret-name>
```

## Database Migrations

When `migrations.enabled` is true (default), the chart renders a post-install/post-upgrade hook job that waits for PostgreSQL and provides a place to add migration commands. Today it does not execute service-specific SQL migrations.

1. Waits for PostgreSQL to be ready
2. Starts placeholder containers for the PostgreSQL-backed services

PostgreSQL-backed services in this repo currently create their tables on startup, so the hook is optional scaffolding rather than the source of truth for schema rollout.

To disable the hook entirely:

```bash
helm install mbookeeping ./helm/mbookeeping --set migrations.enabled=false
```

To re-render the hook after installation:

```bash
helm upgrade mbookeeping ./helm/mbookeeping --set migrations.enabled=true
```

## Upgrading

### Upgrade to a new version

```bash
helm upgrade mbookeeping ./helm/mbookeeping \
  --namespace mbookeeping \
  -f custom-values.yaml
```

### Rolling restart

To perform a rolling restart of all services:

```bash
kubectl rollout restart deployment -n mbookeeping -l app.kubernetes.io/instance=mbookeeping
```

## Development

### Lint the chart

```bash
helm lint ./helm/mbookeeping
```

If Helm is not installed locally, use the containerized equivalent:

```bash
docker run --rm -v "$PWD:/work" -w /work alpine/helm:3.14.4 lint ./helm/mbookeeping
```

### Dry run

```bash
helm install --debug --dry-run mbookeeping ./helm/mbookeeping
```

### Template rendering

```bash
helm template mbookeeping ./helm/mbookeeping
```

Containerized equivalent:

```bash
docker run --rm -v "$PWD:/work" -w /work alpine/helm:3.14.4 template mbookeeping ./helm/mbookeeping >/tmp/mbookeeping-helm.yaml
```

### Full local validation

```bash
# Compose syntax / interpolation
docker compose config

# Helm render path
helm dependency build ./helm/mbookeeping
helm lint ./helm/mbookeeping
helm template mbookeeping ./helm/mbookeeping >/tmp/mbookeeping-helm.yaml
```

### Package the chart

```bash
helm package ./helm/mbookeeping
```

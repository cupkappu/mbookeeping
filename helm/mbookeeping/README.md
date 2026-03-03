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

## Installation

### Add Helm repositories

```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update
```

### Install the chart

```bash
# Install with default values
helm install mbookeeping ./helm/mbookeeping

# Install with custom values
helm install mbookeeping ./helm/mbookeeping -f custom-values.yaml

# Install with specific namespace
helm install mbookeeping ./helm/mbookeeping --namespace mbookeeping --create-namespace
```

### Required: Set JWT Secret

You MUST set a secure JWT secret for production:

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
| `global.jwtSecret` | JWT secret for service authentication | `change-me-in-production` |
| `global.imageRegistry` | Docker image registry | `""` |
| `global.environment` | Environment (development/production) | `development` |

### Database Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `postgresql.enabled` | Enable PostgreSQL | `true` |
| `postgresql.auth.password` | PostgreSQL password | `postgres` |
| `redis.enabled` | Enable Redis | `true` |
| `clickhouse.enabled` | Enable ClickHouse | `true` |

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
│  │ │ :50053   │ │ :50051   │ │ :50052   │ │ :50056   │ │   :50054     │  │  │
│  │ └──────────┘ └──────────┘ └──────────┘ └──────────┘ └──────────────┘  │  │
│  │                                                                       │  │
│  │ ┌──────────┐ ┌──────────┐ ┌──────────┐                               │  │
│  │ │ Category │ │  Report  │ │  Admin   │                               │  │
│  │ │ :8084    │ │ :8085    │ │ :8087    │                               │  │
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
4. **Resource Limits**: Adjust resource limits based on your workload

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

**Service connection issues**: Verify ConfigMaps are correctly mounted

```bash
kubectl get configmaps
kubectl describe configmap <config-name>
```

## Database Migrations

Database migrations run automatically as a post-install/post-upgrade hook when `migrations.enabled` is true (default). The migration job:

1. Waits for PostgreSQL to be ready
2. Runs migrations for all PostgreSQL-based services (identity, transaction, social, category, admin)

To disable automatic migrations:

```bash
helm install mbookeeping ./helm/mbookeeping --set migrations.enabled=false
```

To manually trigger migrations after installation:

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

### Dry run

```bash
helm install --debug --dry-run mbookeeping ./helm/mbookeeping
```

### Template rendering

```bash
helm template mbookeeping ./helm/mbookeeping
```

### Package the chart

```bash
helm package ./helm/mbookeeping
```

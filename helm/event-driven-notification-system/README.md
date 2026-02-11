# Event-Driven Notification System Helm Chart

![Version: 1.0.0](https://img.shields.io/badge/Version-1.0.0-informational?style=flat-square)
![Type: application](https://img.shields.io/badge/Type-application-informational?style=flat-square)
![AppVersion: 1.0.0](https://img.shields.io/badge/AppVersion-1.0.0-informational?style=flat-square)

A Helm chart for deploying the Event-Driven Notification System on Kubernetes with optional PostgreSQL, Redis, RabbitMQ, and Mailpit dependencies.

## Features

- 🚀 **Scalable**: Supports horizontal pod autoscaling
- 🔒 **Secure**: Non-root containers, security contexts, and secrets management
- 📦 **Flexible**: Optional internal or external dependencies
- 🎯 **Production-ready**: Health checks, resource limits, and anti-affinity
- 📊 **Observable**: Built-in health endpoints and metrics
- 🔄 **Event-driven**: Asynchronous processing with RabbitMQ
- 📨 **Multi-channel**: Email, SMS, and Webhook notifications

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+
- PV provisioner support in the underlying infrastructure (if persistence enabled)

## Installing the Chart

### Quick Start (Development)

Install with all internal dependencies enabled:

```bash
helm install notification-system ./event-driven-notification-system
```

### Production Installation

Install with external managed services:

```bash
helm install notification-system ./event-driven-notification-system \
  -f values-production.yaml \
  --set postgresql.external.host=your-rds-endpoint.com \
  --set postgresql.external.password=your-secure-password \
  --set redis.external.host=your-elasticache-endpoint.com \
  --set rabbitmq.external.host=your-amazonmq-endpoint.com \
  --set rabbitmq.external.password=your-secure-password
```

### Install from Namespace

```bash
helm install notification-system ./event-driven-notification-system \
  --namespace notification-system \
  --create-namespace
```

## Uninstalling the Chart

```bash
helm uninstall notification-system
```

## Configuration

The following table lists the configurable parameters of the chart and their default values.

### Application Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of replicas | `1` |
| `image.repository` | Image repository | `torchizm/event-driven-notification-system` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `image.tag` | Image tag | `latest` |
| `config.port` | Application port | `3000` |
| `config.runMigrations` | Run database migrations on startup | `true` |
| `config.migrationsPath` | Path to migration files | `./migrations` |

### Service Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `service.type` | Kubernetes service type | `ClusterIP` |
| `service.port` | Service port | `3000` |
| `service.targetPort` | Container port | `3000` |

### Ingress Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `ingress.enabled` | Enable ingress | `false` |
| `ingress.className` | Ingress class name | `""` |
| `ingress.hosts[0].host` | Hostname | `notification.example.com` |
| `ingress.tls` | TLS configuration | `[]` |

### PostgreSQL Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `postgresql.enabled` | Deploy PostgreSQL | `true` |
| `postgresql.auth.username` | PostgreSQL username | `notification_user` |
| `postgresql.auth.password` | PostgreSQL password | `notification_password` |
| `postgresql.auth.database` | PostgreSQL database name | `notification_db` |
| `postgresql.primary.persistence.enabled` | Enable persistence | `true` |
| `postgresql.primary.persistence.size` | PVC size | `8Gi` |
| `postgresql.external.host` | External PostgreSQL host (if enabled=false) | `""` |
| `postgresql.external.port` | External PostgreSQL port | `5432` |

### Redis Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `redis.enabled` | Deploy Redis | `true` |
| `redis.auth.enabled` | Enable Redis authentication | `false` |
| `redis.auth.password` | Redis password | `""` |
| `redis.master.persistence.enabled` | Enable persistence | `true` |
| `redis.master.persistence.size` | PVC size | `2Gi` |
| `redis.external.host` | External Redis host (if enabled=false) | `""` |
| `redis.external.port` | External Redis port | `6379` |

### RabbitMQ Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `rabbitmq.enabled` | Deploy RabbitMQ | `true` |
| `rabbitmq.auth.username` | RabbitMQ username | `notification_user` |
| `rabbitmq.auth.password` | RabbitMQ password | `notification_password` |
| `rabbitmq.persistence.enabled` | Enable persistence | `true` |
| `rabbitmq.persistence.size` | PVC size | `8Gi` |
| `rabbitmq.external.host` | External RabbitMQ host (if enabled=false) | `""` |
| `rabbitmq.external.port` | External RabbitMQ port | `5672` |

### Mailpit Configuration (Optional SMTP Testing)

| Parameter | Description | Default |
|-----------|-------------|---------|
| `mailpit.enabled` | Deploy Mailpit | `false` |
| `mailpit.service.smtpPort` | SMTP port | `1025` |
| `mailpit.service.webPort` | Web UI port | `8025` |

### Autoscaling Configuration

| Parameter | Description | Default |
|-----------|-------------|---------|
| `autoscaling.enabled` | Enable HPA | `false` |
| `autoscaling.minReplicas` | Minimum replicas | `1` |
| `autoscaling.maxReplicas` | Maximum replicas | `10` |
| `autoscaling.targetCPUUtilizationPercentage` | Target CPU % | `80` |
| `autoscaling.targetMemoryUtilizationPercentage` | Target Memory % | `80` |

### Resource Limits

| Parameter | Description | Default |
|-----------|-------------|---------|
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `512Mi` |
| `resources.requests.cpu` | CPU request | `250m` |
| `resources.requests.memory` | Memory request | `256Mi` |

## Deployment Scenarios

### Scenario 1: Full Stack (All Internal Services)

Perfect for development, testing, and small deployments.

```bash
helm install notification-system ./event-driven-notification-system \
  -f values-development.yaml
```

**What's deployed:**
- ✅ Notification System API
- ✅ PostgreSQL (internal)
- ✅ Redis (internal)
- ✅ RabbitMQ (internal)
- ✅ Mailpit (internal)

### Scenario 2: Hybrid (Internal + External)

Mix of internal and external services.

```bash
helm install notification-system ./event-driven-notification-system \
  --set postgresql.enabled=false \
  --set postgresql.external.host=your-db.com \
  --set postgresql.external.password=secure-pass \
  --set redis.enabled=true \
  --set rabbitmq.enabled=true \
  --set mailpit.enabled=false
```

**What's deployed:**
- ✅ Notification System API
- ❌ PostgreSQL (external managed service)
- ✅ Redis (internal)
- ✅ RabbitMQ (internal)
- ❌ Mailpit (not needed)

### Scenario 3: Production (All External Services)

Recommended for production with managed cloud services.

```bash
helm install notification-system ./event-driven-notification-system \
  -f values-production.yaml
```

**What's deployed:**
- ✅ Notification System API (3+ replicas, autoscaling)
- ❌ PostgreSQL (AWS RDS, Google Cloud SQL, etc.)
- ❌ Redis (AWS ElastiCache, Google Memorystore, etc.)
- ❌ RabbitMQ (AWS AmazonMQ, CloudAMQP, etc.)
- ❌ Mailpit (not needed)

### Scenario 4: Minimal (External Services Only)

Only deploy the application, use all external services.

```bash
helm install notification-system ./event-driven-notification-system \
  --set postgresql.enabled=false \
  --set redis.enabled=false \
  --set rabbitmq.enabled=false \
  --set postgresql.external.host=db.example.com \
  --set postgresql.external.password=pass \
  --set redis.external.host=redis.example.com \
  --set rabbitmq.external.host=mq.example.com \
  --set rabbitmq.external.password=pass
```

## Accessing the Application

### Via Port Forward

```bash
export POD_NAME=$(kubectl get pods -l "app.kubernetes.io/name=event-driven-notification-system" -o jsonpath="{.items[0].metadata.name}")
kubectl port-forward $POD_NAME 8080:3000
```

Then visit:
- API: http://localhost:8080
- Swagger: http://localhost:8080/swagger/
- Health: http://localhost:8080/health

### Via Ingress

If ingress is enabled:
- API: https://notification.yourdomain.com
- Swagger: https://notification.yourdomain.com/swagger/

### Access Mailpit (if enabled)

```bash
kubectl port-forward service/notification-system-mailpit 8025:8025
```

Visit: http://localhost:8025

### Access RabbitMQ Management (if internal)

```bash
kubectl port-forward service/notification-system-rabbitmq 15672:15672
```

Visit: http://localhost:15672
Username: `notification_user`
Password: `notification_password`

## Upgrading

### Upgrade to New Version

```bash
helm upgrade notification-system ./event-driven-notification-system \
  --reuse-values \
  --set image.tag=v1.1.0
```

### Upgrade with New Values

```bash
helm upgrade notification-system ./event-driven-notification-system \
  -f values-production.yaml
```

## Monitoring

### Check Deployment Status

```bash
kubectl get all -l app.kubernetes.io/instance=notification-system
```

### View Logs

```bash
kubectl logs -f deployment/notification-system
```

### Check Health

```bash
kubectl exec -it deployment/notification-system -- wget -O- http://localhost:3000/health
```

### View Metrics

```bash
kubectl exec -it deployment/notification-system -- wget -O- http://localhost:3000/api/metrics
```

## Troubleshooting

### Pod Not Starting

```bash
kubectl describe pod <pod-name>
kubectl logs <pod-name>
```

### Database Connection Issues

```bash
# Check if PostgreSQL is running
kubectl get pods -l app.kubernetes.io/component=postgresql

# Check database logs
kubectl logs <postgresql-pod>

# Test connection from app pod
kubectl exec -it <app-pod> -- nc -zv <db-host> 5432
```

### RabbitMQ Connection Issues

```bash
# Check if RabbitMQ is running
kubectl get pods -l app.kubernetes.io/component=rabbitmq

# Check RabbitMQ logs
kubectl logs <rabbitmq-pod>

# Access RabbitMQ management UI
kubectl port-forward service/notification-system-rabbitmq 15672:15672
```

## Examples

### Example 1: Install with Custom Database Password

```bash
helm install notification-system ./event-driven-notification-system \
  --set postgresql.auth.password=my-secure-password
```

### Example 2: Install with Ingress and TLS

```bash
helm install notification-system ./event-driven-notification-system \
  --set ingress.enabled=true \
  --set ingress.hosts[0].host=notification.example.com \
  --set ingress.tls[0].secretName=notification-tls \
  --set ingress.tls[0].hosts[0]=notification.example.com
```

### Example 3: Install with Autoscaling

```bash
helm install notification-system ./event-driven-notification-system \
  --set autoscaling.enabled=true \
  --set autoscaling.minReplicas=2 \
  --set autoscaling.maxReplicas=10 \
  --set autoscaling.targetCPUUtilizationPercentage=70
```

### Example 4: Install in Air-Gapped Environment

```bash
# Pull and push images to private registry first
docker pull torchizm/event-driven-notification-system:latest
docker tag torchizm/event-driven-notification-system:latest myregistry.com/notification-system:latest
docker push myregistry.com/notification-system:latest

# Install with custom registry
helm install notification-system ./event-driven-notification-system \
  --set image.repository=myregistry.com/notification-system \
  --set image.tag=latest
```

## Security Considerations

1. **Change Default Passwords**: Always change default passwords in production
2. **Use Secrets**: Store sensitive data in Kubernetes secrets
3. **Network Policies**: Implement network policies to restrict traffic
4. **TLS**: Enable TLS for ingress and external connections
5. **RBAC**: Configure appropriate RBAC policies
6. **Pod Security**: Uses non-root user and security contexts

## Contributing

Contributions are welcome! Please submit issues and pull requests to the [GitHub repository](https://github.com/torchizm/event-driven-notification-system).

## License

This Helm chart is licensed under the Apache 2.0 License.

## Support

For support, please open an issue on [GitHub](https://github.com/torchizm/event-driven-notification-system/issues) or contact the maintainers.

---

**Maintained by**: torchizm
**Version**: 1.0.0
**Last Updated**: 2026-02-11

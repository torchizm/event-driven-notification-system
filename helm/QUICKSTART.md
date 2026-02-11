# 🚀 Helm Chart Quick Start Guide

## Prerequisites

- Kubernetes cluster (minikube, kind, GKE, EKS, AKS, etc.)
- Helm 3.0+ installed
- kubectl configured

## Quick Install

### 1. Development (All-in-One)

Deploy everything locally for testing:

```bash
cd /home/ismailkoc/event-driven-notification-system

# Install with all internal services
helm install notification-system ./helm/event-driven-notification-system \
  --namespace dev \
  --create-namespace \
  -f ./helm/event-driven-notification-system/values-development.yaml

# Wait for pods to be ready
kubectl wait --for=condition=ready pod -l app.kubernetes.io/name=event-driven-notification-system -n dev --timeout=300s

# Port forward
kubectl port-forward -n dev service/notification-system-event-driven-notification-system 8080:3000

# Access
open http://localhost:8080/swagger/
```

### 2. Production (External Services)

Deploy with managed cloud services:

```bash
# Install with external services
helm install notification-system ./helm/event-driven-notification-system \
  --namespace production \
  --create-namespace \
  -f ./helm/event-driven-notification-system/values-production.yaml \
  --set postgresql.external.host="your-rds.us-east-1.rds.amazonaws.com" \
  --set postgresql.external.password="YOUR_SECURE_PASSWORD" \
  --set redis.external.host="your-elasticache.cache.amazonaws.com" \
  --set rabbitmq.external.host="your-amazonmq.mq.us-east-1.amazonaws.com" \
  --set rabbitmq.external.password="YOUR_SECURE_PASSWORD"
```

### 3. Hybrid Setup

Mix internal and external services:

```bash
# Use internal RabbitMQ and Redis, external PostgreSQL
helm install notification-system ./helm/event-driven-notification-system \
  --namespace staging \
  --create-namespace \
  --set postgresql.enabled=false \
  --set postgresql.external.host="staging-db.example.com" \
  --set postgresql.external.password="STAGING_PASSWORD" \
  --set redis.enabled=true \
  --set rabbitmq.enabled=true
```

## Common Operations

### Check Status

```bash
# Get all resources
kubectl get all -n dev

# Check pod logs
kubectl logs -n dev -l app.kubernetes.io/name=event-driven-notification-system -f

# Check health
kubectl exec -n dev deployment/notification-system-event-driven-notification-system -- wget -O- http://localhost:3000/health
```

### Upgrade

```bash
# Upgrade to new version
helm upgrade notification-system ./helm/event-driven-notification-system \
  --namespace dev \
  --reuse-values \
  --set image.tag=v1.1.0

# Upgrade with new values
helm upgrade notification-system ./helm/event-driven-notification-system \
  --namespace dev \
  -f ./helm/event-driven-notification-system/values-development.yaml
```

### Uninstall

```bash
helm uninstall notification-system --namespace dev
kubectl delete namespace dev
```

## Access Services

### Main Application

```bash
# Port forward
kubectl port-forward -n dev service/notification-system-event-driven-notification-system 8080:3000

# Endpoints
curl http://localhost:8080/health
curl http://localhost:8080/api/metrics
open http://localhost:8080/swagger/
```

### RabbitMQ Management (if enabled)

```bash
kubectl port-forward -n dev service/notification-system-event-driven-notification-system-rabbitmq 15672:15672
open http://localhost:15672
# Username: notification_user
# Password: notification_password
```

### Mailpit (if enabled)

```bash
kubectl port-forward -n dev service/notification-system-event-driven-notification-system-mailpit 8025:8025
open http://localhost:8025
```

## Testing

### Send Test Notification

```bash
# Get a channel ID first
CHANNEL_ID=$(kubectl exec -n dev deployment/notification-system-event-driven-notification-system -- \
  wget -qO- http://localhost:3000/api/channels | jq -r '.channels[0].id')

# Create notification
kubectl exec -n dev deployment/notification-system-event-driven-notification-system -- \
  wget -qO- --post-data='{
    "user_id": "test_user",
    "type": "email",
    "subject": "Test Notification",
    "body": "This is a test",
    "priority": "high",
    "channels": [
      {
        "channel_id": "'"$CHANNEL_ID"'",
        "recipients": {"emails": ["test@example.com"]}
      }
    ]
  }' --header='Content-Type: application/json' http://localhost:3000/api/notifications
```

## Troubleshooting

### Pods Not Starting

```bash
# Describe pod
kubectl describe pod -n dev -l app.kubernetes.io/name=event-driven-notification-system

# Check events
kubectl get events -n dev --sort-by='.lastTimestamp'

# Check logs
kubectl logs -n dev -l app.kubernetes.io/name=event-driven-notification-system --previous
```

### Database Connection Failed

```bash
# Check PostgreSQL pod
kubectl get pods -n dev -l app.kubernetes.io/component=postgresql

# Check PostgreSQL logs
kubectl logs -n dev -l app.kubernetes.io/component=postgresql

# Test connection
kubectl exec -n dev deployment/notification-system-event-driven-notification-system -- \
  nc -zv notification-system-event-driven-notification-system-postgresql 5432
```

### RabbitMQ Connection Failed

```bash
# Check RabbitMQ pod
kubectl get pods -n dev -l app.kubernetes.io/component=rabbitmq

# Check RabbitMQ logs
kubectl logs -n dev -l app.kubernetes.io/component=rabbitmq

# Check RabbitMQ status
kubectl exec -n dev -l app.kubernetes.io/component=rabbitmq -- rabbitmq-diagnostics status
```

## Cleanup

```bash
# Uninstall release
helm uninstall notification-system -n dev

# Delete PVCs (if persistence enabled)
kubectl delete pvc -n dev --all

# Delete namespace
kubectl delete namespace dev
```

## Package Chart

```bash
# Package for distribution
helm package ./helm/event-driven-notification-system

# Install from package
helm install notification-system ./event-driven-notification-system-1.0.0.tgz
```

## Tips

1. **Start Small**: Begin with development values, then move to production
2. **Use Namespaces**: Separate dev, staging, and production deployments
3. **Check Resources**: Monitor CPU/memory usage and adjust limits
4. **Enable Persistence**: In production, always enable persistence for databases
5. **Use Secrets**: Store passwords in Kubernetes secrets, not in values files
6. **Test First**: Use `--dry-run --debug` to preview changes before applying

---

For complete documentation, see: `helm/event-driven-notification-system/README.md`

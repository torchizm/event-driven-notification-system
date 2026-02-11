# Event-Driven Notification System

A high-performance, scalable notification delivery platform built with Go. Send emails, SMS, and webhooks through multiple channels with built-in queue processing, retry logic, and real-time metrics.

## Why This Exists

Ever needed to send notifications through different channels without rebuilding the wheel each time? This system handles the heavy lifting - queue management, retries, rate limiting, and delivery tracking - so you can focus on your application logic.

## Features

### Core Capabilities

- **Multi-Channel Delivery**: Email (SMTP), SMS (Twilio), Slack, Microsoft Teams, Custom Webhooks
- **Asynchronous Processing**: RabbitMQ-powered queue with priority support
- **Smart Retries**: Exponential backoff with configurable limits
- **Rate Limiting**: Per-channel rate limits using Redis token bucket
- **Real-Time Metrics**: Track delivery rates, queue depth, and success rates
- **Batch Operations**: Send hundreds of notifications in a single API call
- **Channel Fallback**: One notification, multiple channels - if one fails, others still deliver

### Production Ready

- **Health Checks**: Built-in endpoints for monitoring
- **Database Migrations**: Automatic schema management
- **Connection Pooling**: PostgreSQL, Redis, RabbitMQ all optimized
- **Graceful Shutdown**: Finish processing before stopping
- **Docker Support**: Full containerization with Docker Compose
- **Kubernetes Ready**: Helm charts included
- **CI/CD**: GitHub Actions workflow for automated testing and deployment

## Tech Stack

- **Language**: Go 1.25
- **Web Framework**: Fiber v3 (Express-inspired, blazing fast)
- **Database**: PostgreSQL 17 with pgx/v5 driver
- **Queue**: RabbitMQ 3 with priority queues
- **Cache**: Redis 7 for rate limiting and metrics
- **Testing**: Mailpit for local email testing
- **Deployment**: Docker, Kubernetes (K3s), Helm

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.25+ (for local development)
- Make (optional, for convenience commands)

### Run Locally

```bash
# Clone the repository
git clone https://github.com/yourusername/event-driven-notification-system.git
cd event-driven-notification-system

# Start all services with Docker Compose
docker compose up -d

# The API will be available at http://localhost:3002
# Mailpit UI at http://localhost:8025
```

That's it! The system will:

- Start PostgreSQL, Redis, RabbitMQ, and Mailpit
- Run database migrations automatically
- Initialize the notification consumer
- Be ready to accept requests

### Send Your First Notification

```bash
# 1. Create an email channel
curl -X POST http://localhost:3002/api/channels \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Email Channel",
    "type": "email",
    "provider": "smtp",
    "config": {
      "smtp_host": "mailpit",
      "smtp_port": "1025",
      "from_address": "noreply@example.com"
    },
    "is_active": true
  }'

# Save the channel ID from the response

# 2. Send a notification
curl -X POST http://localhost:3002/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "subject": "Welcome!",
    "body": "Thanks for trying out the notification system!",
    "priority": "high",
    "channels": [
      {
        "channel_id": "YOUR_CHANNEL_ID",
        "recipients": {
          "emails": ["user@example.com"]
        }
      }
    ]
  }'

# 3. Check Mailpit to see your email
open http://localhost:8025
```

## API Documentation

### Interactive API Docs

Visit http://localhost:3002/swagger/ for the full Swagger UI with interactive examples.

### Key Endpoints

#### Health Check

```bash
GET /health

Response:
{
  "status": "healthy",
  "database": "connected",
  "redis": "connected",
  "rabbitmq": "connected"
}
```

#### Create Notification

```bash
POST /api/notifications

Body:
{
  "type": "email",
  "subject": "Your order shipped",
  "body": "Track your package: https://...",
  "priority": "normal",
  "channels": [
    {
      "channel_id": "uuid",
      "recipients": {
        "emails": ["customer@example.com"]
      }
    }
  ]
}
```

#### Batch Notifications

```bash
POST /api/notifications/batch

Body:
{
  "notifications": [
    {...},
    {...},
    {...}
  ]
}
```

#### Get Metrics

```bash
GET /api/metrics

Response:
{
  "total_created": 1234,
  "total_sent": 1200,
  "total_failed": 34,
  "success_rate": 97.2,
  "queue_depth": 5,
  "last_minute_rate": 12.5,
  "last_hour_rate": 8.3
}
```

## Architecture

### How It Works

```
┌─────────────┐
│  HTTP API   │  Create notification via REST
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ PostgreSQL  │  Store notification + channels
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  RabbitMQ   │  Queue for async processing
└──────┬──────┘
       │
       ▼
┌─────────────┐
│  Consumer   │  Pick up from queue
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Sender    │  Deliver via SMTP/SMS/Webhook
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Update    │  Mark as sent/failed
└─────────────┘
```

### Database Schema

**notification_channels** - Define delivery channels (SMTP, Twilio, etc.)

- Stores provider credentials and configuration
- Supports multiple channels of the same type
- Rate limiting and retry settings per channel

**notifications** - Track individual notifications

- Status: pending → processing → sent/failed
- Priority levels for queue ordering
- Scheduled delivery support

**notification_channels_notifications** - Many-to-many junction

- One notification can use multiple channels
- Track per-channel delivery status
- Individual recipient lists per channel

### Why This Design?

**Asynchronous by Default**: API returns immediately, processing happens in background. Your users don't wait for email servers to respond.

**Fault Tolerant**: If SMTP is down, RabbitMQ keeps messages safe until it recovers. Built-in retries with exponential backoff.

**Scalable**: Horizontal scaling ready. Add more consumer workers to process faster. Redis-based rate limiting prevents overwhelming downstream services.

**Observable**: Real-time metrics, detailed logs, health checks. You always know what's happening.

## Development

### Running Without Docker

```bash
# Install dependencies
go mod download

# Set up environment
cp .env.example .env
# Edit .env with your database/redis/rabbitmq settings

# Run migrations
migrate -path ./migrations -database "postgres://..." up

# Run the application
go run cmd/server/main.go

# Or use Air for hot reload
air
```

### Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── config/          # Configuration and connections
│   ├── handlers/        # HTTP request handlers
│   ├── middleware/      # HTTP middleware
│   ├── models/          # Data models
│   ├── repositories/    # Database access layer
│   ├── services/        # Business logic (senders, validators, metrics)
│   └── queue/           # RabbitMQ producer/consumer
├── pkg/
│   ├── errors/          # Custom error types
│   └── utils/           # Helper functions
├── migrations/          # Database migrations
├── helm/                # Kubernetes Helm charts
└── .github/workflows/   # CI/CD pipelines
```

### Adding a New Channel Type

1. Create sender in `internal/services/`:

```go
type SlackSender struct {
    config models.JSONB
}

func (s *SlackSender) Send(ctx context.Context, notification *models.Notification, recipients models.JSONB) error {
    // Implementation
}
```

2. Register in `cmd/server/main.go`:

```go
slackSender := services.NewSlackSender(nil)
senderFactory.Register(slackSender)
```

3. Add to consumer's sender factory (in `internal/queue/consumer.go`):

```go
case models.NotificationTypeSlack:
    return services.NewSlackSender(channel.Config), nil
```

That's it! The system will handle queuing, retries, and status tracking.

### Testing

```bash
# Run all tests
go test ./...

# With coverage
go test -cover ./...

# Specific package
go test ./internal/services/...
```

## Deployment

### Docker Compose (Local/Dev)

```bash
docker compose up -d
```

Access:

- API: http://localhost:3002
- Mailpit: http://localhost:8025
- RabbitMQ Management: http://localhost:15673

### Kubernetes (Production)

```bash
# Install with Helm
helm install notif ./helm/event-driven-notification-system \
  --namespace notification-system \
  --create-namespace

# Upgrade
helm upgrade notif ./helm/event-driven-notification-system \
  --namespace notification-system

# Uninstall
helm uninstall notif --namespace notification-system
```

See `helm/event-driven-notification-system/values.yaml` for configuration options.

### Environment Variables

**Required:**

```bash
DATABASE_HOST=localhost
DATABASE_USER=notification_user
DATABASE_PASSWORD=your_password
DATABASE_NAME=notification_db

REDIS_HOST=localhost
REDIS_PORT=6379

RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=notification_user
RABBITMQ_PASSWORD=your_password
```

**Optional:**

```bash
PORT=3000                           # HTTP server port
RUN_MIGRATIONS=true                 # Auto-run migrations on startup
RABBITMQ_QUEUE_NAME=notifications   # Queue name
RABBITMQ_CONSUMER_PREFETCH=1        # Messages to process concurrently
```

See `.env.example` for the complete list.

## Monitoring

### Health Checks

```bash
# Application health
curl http://localhost:3002/health

# Liveness probe (K8s)
curl http://localhost:3002/health

# Readiness probe (K8s)
curl http://localhost:3002/health
```

### Metrics

```bash
# Real-time metrics
curl http://localhost:3002/api/metrics

# RabbitMQ Management UI
open http://localhost:15673
# Default credentials: guest/guest
```

### Logs

```bash
# Docker Compose
docker compose logs -f web

# Kubernetes
kubectl logs -f deployment/notif-event-driven-notification-system \
  -n notification-system
```

## Performance

### Benchmarks

Tested on a modest 2 CPU / 4GB RAM setup:

- **Throughput**: 500-1000 notifications/second
- **API Response Time**: <10ms (returns immediately, processes async)
- **Queue Latency**: <50ms from queue to delivery
- **Database Connections**: Pool of 25 (configurable)

### Scaling

**Horizontal Scaling:**

- Run multiple consumer instances
- Each consumes from the same queue (fair distribution)
- Add more API replicas behind a load balancer

**Vertical Scaling:**

- Increase `DATABASE_MAX_CONNS` for more concurrent DB operations
- Increase `RABBITMQ_CONSUMER_PREFETCH` to process more messages in parallel
- More RAM = better queue/cache performance

## Troubleshooting

### Notifications Stuck in "Pending"

Check the consumer is running:

```bash
docker compose logs web | grep "Consumer"
# Should see: "[Consumer] Started consuming from queue: notifications"
```

### SMTP Connection Refused

Verify Mailpit is running and accessible:

```bash
docker compose ps mailpit
curl http://localhost:8025/api/v1/info
```

### Database Connection Errors

Check PostgreSQL is healthy:

```bash
docker compose ps postgres
docker compose logs postgres
```

Verify credentials in `.env` match `docker-compose.yaml`.

### Queue Not Processing

Check RabbitMQ:

```bash
# Management UI
open http://localhost:15673

# Check queue depth
curl -u guest:guest http://localhost:15673/api/queues/%2F/notifications
```

## Contributing

Contributions are welcome! Here's how:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests (`go test ./...`)
5. Run linter (`golangci-lint run`)
6. Commit (`git commit -m 'Add amazing feature'`)
7. Push (`git push origin feature/amazing-feature`)
8. Open a Pull Request

### Code Style

- Follow Go conventions (gofmt, go vet)
- Write tests for new features
- Keep functions small and focused
- Document exported functions
- Use meaningful variable names

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Roadmap

- [ ] Prometheus metrics exporter
- [ ] Grafana dashboards
- [ ] Dead letter queue for failed messages
- [ ] Template system for notification content
- [ ] User preference management (unsubscribe, channel selection)
- [ ] Delivery scheduling (send at specific time)
- [ ] A/B testing support
- [ ] Webhook callbacks for delivery status
- [ ] Multi-tenancy support

## Acknowledgments

Built with these amazing tools:

- [Fiber](https://gofiber.io/) - Web framework
- [pgx](https://github.com/jackc/pgx) - PostgreSQL driver
- [go-redis](https://github.com/redis/go-redis) - Redis client
- [amqp091-go](https://github.com/rabbitmq/amqp091-go) - RabbitMQ client
- [Mailpit](https://github.com/axllent/mailpit) - SMTP testing

## Support

- **Issues**: [GitHub Issues](https://github.com/yourusername/event-driven-notification-system/issues)
- **Documentation**: [Wiki](https://github.com/yourusername/event-driven-notification-system/wiki)
- **Discussions**: [GitHub Discussions](https://github.com/yourusername/event-driven-notification-system/discussions)

## Fun Facts

Building this wasn't just about code. Here's what fueled the development:

☕ **14 cups of coffee** were consumed during the creation of this project. Yes, I counted. My hands were shaking by cup 12, but the code was clean.

🎵 **Most played song**: [Ucmam Lazim - Sunset Stream](https://open.spotify.com/track/5kmrzxKJguisssx3qB4jl7?si=59ccd1b626754a7b). This track was on repeat so much that Spotify probably thinks I'm stuck in a loop. If you're debugging a tricky RabbitMQ issue at 2 AM, give it a listen.

🤖 **Pair programming with AI**: The WebSocket frontend was 100% and rest is 50/50 collaboration with Claude AI. Turns out AI is pretty good at Go when you've had 14 coffees and can't remember if it's `update NotificationStatusUpdate` or `update *NotificationStatusUpdate`. We make a good team.

---

Made with ❤️ (and probably too much caffeine) by developers, for developers.

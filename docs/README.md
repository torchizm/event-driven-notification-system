# API Documentation

This directory contains auto-generated **Swagger/OpenAPI 3.0** documentation for the Event-Driven Notification System API.

## Files

- **`swagger.json`** - OpenAPI specification in JSON format
- **`swagger.yaml`** - OpenAPI specification in YAML format
- **`docs.go`** - Generated Go code for embedding the spec

## Accessing the Documentation

### Swagger UI (Interactive)

Once the server is running, access the interactive API documentation at:

```
http://localhost:3001/swagger/
```

**✨ Dynamic Host Detection:**

The Swagger UI automatically uses the **current domain** - no hardcoded URLs!

- Works with `localhost`, `127.0.0.1`, IP addresses, domain names
- Supports both HTTP and HTTPS
- No configuration needed when deploying to staging/production
- API base URL is set to: `{current-protocol}://{current-host}/api`

**Features:**
- Browse all API endpoints organized by tags (Notifications, Channels, Monitoring)
- View detailed request/response schemas
- **Try it out** - Execute API calls directly from the browser
- See example request bodies and responses
- Download OpenAPI spec files

### Import into API Clients

You can import the OpenAPI specification into various API clients:

**Postman:**
1. File → Import → Upload `swagger.json`
2. All endpoints will be imported as a collection

**Insomnia:**
1. Preferences → Data → Import Data → From File
2. Select `swagger.yaml`

**VS Code REST Client:**
- Install "REST Client" extension
- Use the spec for auto-completion and validation

## Regenerating Documentation

When you modify API handlers or models, regenerate the docs:

```bash
~/go/bin/swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
```

**When to regenerate:**
- After adding new endpoints
- After changing request/response models
- After updating Swagger annotations in code

## Swagger Annotations

API documentation is generated from inline comments in the code:

### Main Application Info
See `cmd/server/main.go` for general API metadata:
- Title, version, description
- Host, base path, schemes
- Contact and license information

### Endpoint Documentation
See handler files for endpoint-specific docs:
- `internal/handlers/notification_handler.go` - Notification endpoints
- `internal/handlers/notification_channel_handler.go` - Channel endpoints
- `internal/handlers/metrics_handler.go` - Metrics endpoint

### Model Schemas
Models in `internal/models/` are automatically parsed for schema generation.

## API Overview

### Tags

Documentation is organized into these categories:

- **Notifications** - Create, retrieve, list, and batch notifications
- **Channels** - Manage notification delivery channels (Email, SMS, Webhook)
- **Monitoring** - System metrics and health checks

### Base Path

All API endpoints are prefixed with `/api`:
```
http://localhost:3001/api/notifications
http://localhost:3001/api/channels
http://localhost:3001/api/metrics
```

### Response Codes

- **200** - Success (GET requests)
- **201** - Created (POST requests)
- **204** - No Content (DELETE requests)
- **207** - Multi-Status (Batch operations with partial success)
- **400** - Bad Request (Validation errors)
- **404** - Not Found
- **409** - Conflict (Duplicate resources)
- **500** - Internal Server Error
- **503** - Service Unavailable (Health check failure)

## Examples

### Create Notification

```bash
curl -X POST http://localhost:3001/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "subject": "Welcome!",
    "body": "Thanks for signing up",
    "priority": "high",
    "channels": [{
      "channel_id": "550e8400-e29b-41d4-a716-446655440000",
      "recipients": {"emails": ["user@example.com"]}
    }]
  }'
```

### Get Metrics

```bash
curl http://localhost:3001/api/metrics | jq .
```

### List Notifications

```bash
curl "http://localhost:3001/api/notifications?status=sent&limit=10"
```

## Validation

The API includes comprehensive validation:

- **Character limits**: Subject (500), Body (5000), Email (254)
- **Format validation**: Email (RFC 5322), Phone (E.164)
- **Limits**: Max 10 channels per notification, max 100 recipients per channel
- **Batch limits**: 1-1000 notifications per batch request

See the Swagger UI for detailed validation rules on each field.

## WebSocket Endpoint

For real-time updates, use the WebSocket endpoint:

```
ws://localhost:3001/ws/notifications/{id}
```

This endpoint is not included in the REST API docs as it's a WebSocket connection. See the demo UI at http://localhost:3001/demo for usage.

## Production Considerations

Before deploying to production:

1. **Update host** in `cmd/server/main.go`:
   ```go
   // @host api.yourdomain.com
   ```

2. **Change schemes** to HTTPS:
   ```go
   // @schemes https
   ```

3. **Add authentication** (if required):
   ```go
   // @securityDefinitions.apikey ApiKeyAuth
   // @in header
   // @name Authorization
   ```

4. **Regenerate docs** with production values

## Resources

- [Swagger/OpenAPI Specification](https://swagger.io/specification/)
- [Swag Documentation](https://github.com/swaggo/swag)
- [Swagger UI](https://swagger.io/tools/swagger-ui/)

---

**Auto-generated** using [swaggo/swag](https://github.com/swaggo/swag)
**Last updated:** Run `swag init` to regenerate

# WebSocket Demo - Real-Time Notification Updates

This interactive web interface demonstrates the WebSocket real-time updates feature of the notification system.

## 🚀 Quick Start

### 1. Access the Demo

Open your browser and navigate to:
- **Primary URL:** http://localhost:3001/demo
- **Alternative:** http://localhost:3001/

### 2. Create a Test Notification

Using curl:
```bash
curl -X POST http://localhost:3001/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "subject": "Test Notification",
    "body": "Testing real-time updates",
    "priority": "normal",
    "channels": [{
      "channel_id": "your-channel-id",
      "recipients": {"emails": ["test@example.com"]}
    }]
  }'
```

### 3. Copy the Notification ID

The API response will include an `id` field:
```json
{
  "id": "dc45b870-5226-4ac3-be06-8abc68a7f63e",
  ...
}
```

### 4. Watch Real-Time Updates

1. Paste the notification ID in the input field
2. Click "Connect"
3. Watch as status updates appear in real-time!

## 📊 Features

### Connection Status
- **Disconnected** (Red) - Not connected
- **Connecting** (Yellow) - Establishing connection
- **Connected** (Green) - Actively receiving updates

### Real-Time Updates
Each update card shows:
- **Status Badge** - Current notification status (pending, processing, sent, failed)
- **Channel Name** - Which channel is processing (if applicable)
- **Message** - Detailed update message
- **Timestamp** - Exact time of the update

### Live Statistics
- **Total Updates** - Number of updates received
- **Current Status** - Latest notification status
- **Connected Time** - How long you've been connected

## 🎨 UI Elements

### Status Colors
- **Pending** - Blue (`#e3f2fd`)
- **Processing** - Orange (`#fff3e0`)
- **Sent** - Green (`#e8f5e9`)
- **Failed** - Red (`#ffebee`)

### Animations
- Smooth slide-in animations for new updates
- Pulsing status indicator dot
- Hover effects on buttons

## 🔧 Technical Details

### WebSocket Endpoint
```
ws://localhost:3001/ws/notifications/:id
```

### Message Format

**Initial Status:**
```json
{
  "type": "initial_status",
  "status": "pending"
}
```

**Status Update:**
```json
{
  "notification_id": "uuid",
  "status": "processing",
  "channel": "Email Channel",
  "message": "Notification is being processed",
  "timestamp": "2026-02-11T01:25:12Z"
}
```

### Status Flow
1. **pending** → Initial state when notification is created
2. **processing** → Consumer picked up the message
3. **sent** → Successfully delivered through all channels
4. **failed** → Delivery failed

## 📝 Example Workflow

### Complete Test Scenario

```bash
# 1. Create a notification
RESPONSE=$(curl -s -X POST http://localhost:3001/api/notifications \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "subject": "Demo Test",
    "body": "Real-time demo",
    "channels": [{
      "channel_id": "your-channel-id",
      "recipients": {"emails": ["demo@example.com"]}
    }]
  }')

# 2. Extract notification ID
NOTIF_ID=$(echo $RESPONSE | jq -r '.id')
echo "Notification ID: $NOTIF_ID"

# 3. Open browser to http://localhost:3001/demo
# 4. Paste the ID and connect
# 5. Watch real-time updates!
```

## 🎯 Use Cases

### Development & Debugging
- Monitor notification processing in real-time
- Debug delivery issues
- Verify status transitions
- Track processing time

### Demonstrations
- Show clients how notifications work
- Present system capabilities
- Explain event-driven architecture

### Monitoring
- Watch live notification flow
- Identify bottlenecks
- Track success/failure rates

## 🔐 Security Note

**Production Considerations:**
- Add authentication for WebSocket connections
- Validate user permissions for notification access
- Implement rate limiting
- Add CORS configuration
- Use WSS (WebSocket Secure) instead of WS

## 🐛 Troubleshooting

### Connection Fails
- Verify notification ID is valid UUID format
- Check if notification exists in database
- Ensure server is running on port 3001
- Check browser console for errors

### No Updates Received
- Verify notification is being processed (check metrics)
- Ensure RabbitMQ consumer is running
- Check server logs for errors
- Verify Redis pub/sub is working

### Updates Not Appearing
- Refresh the page and reconnect
- Clear browser cache
- Check WebSocket connection in Network tab
- Verify notification status hasn't already completed

## 📱 Browser Compatibility

Tested and working on:
- ✅ Chrome 90+
- ✅ Firefox 88+
- ✅ Safari 14+
- ✅ Edge 90+

## 🎨 Customization

The HTML file is standalone and can be customized:
- Modify colors in the `<style>` section
- Adjust WebSocket URL in JavaScript
- Add custom animations
- Change layout and components

## 📚 Additional Resources

- [WebSocket API Documentation](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket)
- [Notification System Metrics](http://localhost:3001/api/metrics)
- [API Documentation](../CLAUDE.md)

## 🤝 Contributing

To improve the demo:
1. Edit `web/websocket-demo.html`
2. Test with various notification types
3. Ensure responsive design works
4. Check cross-browser compatibility

---

**Created for:** Event-Driven Notification System
**Location:** `/web/websocket-demo.html`
**Access:** http://localhost:3001/demo

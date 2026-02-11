#!/bin/bash

# Test Email Notification Script
# This script creates a test email channel and sends a test notification

set -e

API_URL="${API_URL:-http://localhost:3001}"

echo "═══════════════════════════════════════════════════════════════"
echo "Testing Email Notifications with Mailpit"
echo "═══════════════════════════════════════════════════════════════"
echo ""

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Step 1: Create Email Channel
echo -e "${BLUE}Step 1: Creating Email Channel${NC}"
echo "-----------------------------------------------------------"

CHANNEL_RESPONSE=$(curl -s -X POST "${API_URL}/api/channels" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test SMTP Channel (Mailpit)",
    "type": "email",
    "provider": "smtp",
    "config": {
      "smtp_host": "localhost",
      "smtp_port": "1025",
      "from_address": "noreply@notification-system.local",
      "from_name": "Notification System Test",
      "username": "",
      "password": "",
      "use_tls": false
    },
    "is_active": true,
    "is_default": true,
    "priority": 1,
    "rate_limit_per_min": 60,
    "max_retries": 3,
    "retry_delay_ms": 1000
  }')

CHANNEL_ID=$(echo "$CHANNEL_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -z "$CHANNEL_ID" ]; then
  echo -e "${YELLOW}⚠ Channel might already exist or creation failed${NC}"
  echo "Response: $CHANNEL_RESPONSE"
  echo ""
  echo "Trying to get existing channels..."
  CHANNELS=$(curl -s "${API_URL}/api/channels")
  CHANNEL_ID=$(echo "$CHANNELS" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
fi

echo -e "${GREEN}✓ Channel ID: ${CHANNEL_ID}${NC}"
echo ""

# Step 2: Create Test Notification
echo -e "${BLUE}Step 2: Creating Test Notification${NC}"
echo "-----------------------------------------------------------"

NOTIFICATION_RESPONSE=$(curl -s -X POST "${API_URL}/api/notifications" \
  -H "Content-Type: application/json" \
  -d "{
    \"user_id\": \"test_user_123\",
    \"type\": \"email\",
    \"subject\": \"Test Email Notification - $(date +%H:%M:%S)\",
    \"body\": \"This is a test email notification sent at $(date).\\n\\nThis email should appear in Mailpit web UI at http://localhost:8025\",
    \"priority\": \"high\",
    \"channels\": [
      {
        \"channel_id\": \"${CHANNEL_ID}\",
        \"recipients\": {
          \"emails\": [\"test@example.com\", \"admin@example.com\"]
        }
      }
    ]
  }")

NOTIFICATION_ID=$(echo "$NOTIFICATION_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

echo -e "${GREEN}✓ Notification ID: ${NOTIFICATION_ID}${NC}"
echo ""

# Step 3: Wait for processing
echo -e "${BLUE}Step 3: Waiting for notification to be processed${NC}"
echo "-----------------------------------------------------------"
echo "Waiting 3 seconds for async processing..."
sleep 3
echo ""

# Step 4: Check notification status
echo -e "${BLUE}Step 4: Checking Notification Status${NC}"
echo "-----------------------------------------------------------"

if [ ! -z "$NOTIFICATION_ID" ]; then
  STATUS_RESPONSE=$(curl -s "${API_URL}/api/notifications/${NOTIFICATION_ID}")
  STATUS=$(echo "$STATUS_RESPONSE" | grep -o '"status":"[^"]*' | cut -d'"' -f4)
  echo -e "${GREEN}✓ Status: ${STATUS}${NC}"
  echo ""
fi

# Step 5: Display results
echo "═══════════════════════════════════════════════════════════════"
echo -e "${GREEN}✓ Test Complete!${NC}"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "Next Steps:"
echo "  1. Open Mailpit Web UI: http://localhost:8025"
echo "  2. You should see the test email in the inbox"
echo "  3. Click on the email to view its content"
echo ""
echo "Email Details:"
echo "  From: Notification System Test <noreply@notification-system.local>"
echo "  To: test@example.com, admin@example.com"
echo "  Subject: Test Email Notification - $(date +%H:%M:%S)"
echo ""
echo "Mailpit Features:"
echo "  • View all sent emails"
echo "  • HTML and plain text preview"
echo "  • View raw email source"
echo "  • Check headers and attachments"
echo "  • No emails are actually sent (captured locally)"
echo ""

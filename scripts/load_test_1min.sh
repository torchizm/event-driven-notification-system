#!/bin/bash

# 1-Minute Load Test Script
# Creates unlimited channel and sends maximum notifications for 60 seconds

set -e

API_URL="${API_URL:-http://localhost:3001}"
TEST_DURATION=60  # seconds

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo "═══════════════════════════════════════════════════════════════"
echo "1-Minute Load Test - Unlimited Channel"
echo "═══════════════════════════════════════════════════════════════"
echo ""

# Step 1: Create unlimited channel
echo -e "${BLUE}Creating Unlimited Email Channel${NC}"
CHANNEL_RESPONSE=$(curl -s -X POST "${API_URL}/api/channels" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Unlimited Load Test Channel",
    "type": "email",
    "provider": "smtp",
    "config": {
      "smtp_host": "localhost",
      "smtp_port": "1025",
      "from_address": "loadtest@unlimited.local",
      "from_name": "Load Test Unlimited",
      "use_tls": false
    },
    "is_active": true,
    "rate_limit_per_sec": 0,
    "max_retries": 3
  }')

CHANNEL_ID=$(echo "$CHANNEL_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -z "$CHANNEL_ID" ]; then
  echo -e "${YELLOW}Getting existing unlimited channel...${NC}"
  CHANNELS=$(curl -s "${API_URL}/api/channels")
  CHANNEL_ID=$(echo "$CHANNELS" | grep -B5 -A5 "Unlimited Load Test" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
fi

echo "Channel ID: ${CHANNEL_ID}"
echo ""

# Step 2: Start load test
echo -e "${BLUE}Starting 1-Minute Load Test${NC}"
echo "Duration: ${TEST_DURATION} seconds"
echo "Starting at: $(date '+%Y-%m-%d %H:%M:%S')"
echo ""

# Temporary files
RESULTS_FILE=$(mktemp)
ERRORS_FILE=$(mktemp)

# Counter
TOTAL_SENT=0
START_TIME=$(date +%s)
END_TIME=$((START_TIME + TEST_DURATION))

# Send notifications continuously for 60 seconds
while [ $(date +%s) -lt $END_TIME ]; do
  BATCH_START=$(date +%s.%N)

  # Send batch of 10 in parallel
  for i in {1..10}; do
    {
      HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${API_URL}/api/notifications" \
        -H "Content-Type: application/json" \
        -d "{
          \"user_id\": \"loadtest_$(date +%s%N)_$i\",
          \"type\": \"email\",
          \"subject\": \"Load Test\",
          \"body\": \"Testing\",
          \"priority\": \"normal\",
          \"channels\": [{
            \"channel_id\": \"${CHANNEL_ID}\",
            \"recipients\": {\"emails\": [\"test@example.com\"]}
          }]
        }")

      if [ "$HTTP_CODE" = "201" ]; then
        echo "201" >> "$RESULTS_FILE"
      else
        echo "$HTTP_CODE" >> "$ERRORS_FILE"
      fi
    } &
  done

  wait
  TOTAL_SENT=$((TOTAL_SENT + 10))

  # Show progress every 10 seconds
  ELAPSED=$(($(date +%s) - START_TIME))
  if [ $((ELAPSED % 10)) -eq 0 ] && [ $ELAPSED -gt 0 ]; then
    echo "  [$ELAPSED s] Sent: $TOTAL_SENT notifications..."
  fi
done

wait  # Wait for all background jobs

ACTUAL_END_TIME=$(date +%s)
ACTUAL_DURATION=$((ACTUAL_END_TIME - START_TIME))

echo ""
echo "Test completed at: $(date '+%Y-%m-%d %H:%M:%S')"
echo ""

# Step 3: Collect metrics
echo -e "${BLUE}Collecting Metrics${NC}"
sleep 5  # Wait for consumer to process

CREATED_COUNT=$(cat "$RESULTS_FILE" 2>/dev/null | wc -l || echo "0")
ERROR_COUNT=$(cat "$ERRORS_FILE" 2>/dev/null | wc -l || echo "0")

# Query database for delivered count
DELIVERED_COUNT=$(docker exec notification_postgres psql -U notification_user -d notification_db -t -c "
  SELECT COUNT(*) FROM notifications
  WHERE user_id LIKE 'loadtest_%'
  AND status = 'sent'
  AND created_at > NOW() - INTERVAL '2 minutes';
" 2>/dev/null | tr -d ' ' || echo "0")

FAILED_COUNT=$(docker exec notification_postgres psql -U notification_user -d notification_db -t -c "
  SELECT COUNT(*) FROM notifications
  WHERE user_id LIKE 'loadtest_%'
  AND status = 'failed'
  AND created_at > NOW() - INTERVAL '2 minutes';
" 2>/dev/null | tr -d ' ' || echo "0")

PENDING_COUNT=$(docker exec notification_postgres psql -U notification_user -d notification_db -t -c "
  SELECT COUNT(*) FROM notifications
  WHERE user_id LIKE 'loadtest_%'
  AND status IN ('pending', 'processing')
  AND created_at > NOW() - INTERVAL '2 minutes';
" 2>/dev/null | tr -d ' ' || echo "0")

# Calculate rates
REQUESTS_PER_SEC=$((CREATED_COUNT / ACTUAL_DURATION))
DELIVERED_PER_SEC=$((DELIVERED_COUNT / ACTUAL_DURATION))

# Get system specs
CPU_MODEL=$(lscpu | grep "Model name" | sed 's/Model name: *//' | xargs)
CPU_CORES=$(nproc)
TOTAL_RAM=$(free -h | awk '/^Mem:/ {print $2}')
OS_VERSION=$(lsb_release -d | cut -f2)

# Step 4: Generate markdown report
REPORT_FILE="LOAD_TEST_REPORT_$(date +%Y%m%d_%H%M%S).md"

cat > "$REPORT_FILE" << EOF
# Load Test Report

## Test Information

- **Date**: $(date '+%Y-%m-%d')
- **Time**: $(date '+%H:%M:%S %Z')
- **Duration**: ${ACTUAL_DURATION} seconds
- **Channel**: Unlimited (no rate limit)

## System Specifications

- **OS**: ${OS_VERSION}
- **CPU**: ${CPU_MODEL}
- **CPU Cores**: ${CPU_CORES}
- **RAM**: ${TOTAL_RAM}

## Load Test Metrics

### Request Metrics

| Metric | Count | Rate/sec |
|--------|-------|----------|
| **Created** | ${CREATED_COUNT} | ${REQUESTS_PER_SEC} |
| **Delivered** | ${DELIVERED_COUNT} | ${DELIVERED_PER_SEC} |
| **Failed** | ${FAILED_COUNT} | - |
| **Pending** | ${PENDING_COUNT} | - |
| **Errors** | ${ERROR_COUNT} | - |

### Performance Summary

- **Total Requests Sent**: ${CREATED_COUNT}
- **Success Rate**: $(awk "BEGIN {printf \"%.2f\", (${DELIVERED_COUNT}/${CREATED_COUNT})*100}")%
- **Average Throughput**: ${REQUESTS_PER_SEC} req/sec
- **Average Delivery Rate**: ${DELIVERED_PER_SEC} msg/sec

### Status Breakdown

\`\`\`
Created:   ${CREATED_COUNT}
Delivered: ${DELIVERED_COUNT}
Failed:    ${FAILED_COUNT}
Pending:   ${PENDING_COUNT}
Errors:    ${ERROR_COUNT}
\`\`\`

## Notes

- Test ran for ${ACTUAL_DURATION} seconds
- Channel configured with no rate limiting (rate_limit_per_sec = 0)
- All notifications sent to Mailpit test SMTP server
- Consumer processed messages asynchronously via RabbitMQ

EOF

echo ""
echo "═══════════════════════════════════════════════════════════════"
echo -e "${GREEN}Load Test Complete!${NC}"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "Results:"
echo "  Created:   ${CREATED_COUNT} notifications"
echo "  Delivered: ${DELIVERED_COUNT} notifications"
echo "  Failed:    ${FAILED_COUNT} notifications"
echo "  Pending:   ${PENDING_COUNT} notifications"
echo "  Errors:    ${ERROR_COUNT} errors"
echo ""
echo "  Throughput: ${REQUESTS_PER_SEC} req/sec"
echo "  Delivery:   ${DELIVERED_PER_SEC} msg/sec"
echo ""
echo "Report saved to: ${REPORT_FILE}"
echo ""

# Cleanup
rm -f "$RESULTS_FILE" "$ERRORS_FILE"

# Display the report
cat "$REPORT_FILE"

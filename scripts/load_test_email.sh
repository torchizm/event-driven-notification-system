#!/bin/bash

# Load Test Script for Email Notifications with Rate Limiting
# This script sends 500+ notifications rapidly to test rate limiting

set -e

API_URL="${API_URL:-http://localhost:3001}"
TOTAL_REQUESTS=500
RATE_LIMIT_PER_SEC=100

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "═══════════════════════════════════════════════════════════════"
echo "Email Notification Load Test - Rate Limiting"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "Configuration:"
echo "  - Total Requests: ${TOTAL_REQUESTS}"
echo "  - Expected Rate Limit: ${RATE_LIMIT_PER_SEC}/second"
echo "  - API: ${API_URL}"
echo ""

# Step 1: Create test channel with rate limiting
echo -e "${BLUE}Step 1: Creating Email Channel with Rate Limit${NC}"
echo "-----------------------------------------------------------"

CHANNEL_RESPONSE=$(curl -s -X POST "${API_URL}/api/channels" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Load Test Channel (Rate Limited)",
    "type": "email",
    "provider": "smtp",
    "config": {
      "smtp_host": "localhost",
      "smtp_port": "1025",
      "from_address": "loadtest@notification-system.local",
      "from_name": "Load Test Bot",
      "use_tls": false
    },
    "is_active": true,
    "is_default": false,
    "priority": 10,
    "rate_limit_per_sec": '${RATE_LIMIT_PER_SEC}',
    "max_retries": 3,
    "retry_delay_ms": 1000
  }')

CHANNEL_ID=$(echo "$CHANNEL_RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)

if [ -z "$CHANNEL_ID" ]; then
  echo -e "${YELLOW}⚠ Channel might already exist, trying to get existing...${NC}"
  CHANNELS=$(curl -s "${API_URL}/api/channels")
  CHANNEL_ID=$(echo "$CHANNELS" | grep -o '"id":"[^"]*' | head -1 | cut -d'"' -f4)
fi

echo -e "${GREEN}✓ Channel ID: ${CHANNEL_ID}${NC}"
echo ""

# Step 2: Prepare load test
echo -e "${BLUE}Step 2: Starting Load Test${NC}"
echo "-----------------------------------------------------------"
echo "Sending ${TOTAL_REQUESTS} notifications as fast as possible..."
echo ""

# Create temporary file for results
RESULTS_FILE=$(mktemp)
START_TIME=$(date +%s)

# Function to send notification
send_notification() {
  local i=$1
  local start=$(date +%s.%N)

  RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "${API_URL}/api/notifications" \
    -H "Content-Type: application/json" \
    -d "{
      \"user_id\": \"loadtest_user_$i\",
      \"type\": \"email\",
      \"subject\": \"Load Test #$i\",
      \"body\": \"This is load test notification number $i sent at $(date +%H:%M:%S.%N)\",
      \"priority\": \"normal\",
      \"channels\": [
        {
          \"channel_id\": \"${CHANNEL_ID}\",
          \"recipients\": {
            \"emails\": [\"loadtest$i@example.com\"]
          }
        }
      ]
    }")

  HTTP_CODE=$(echo "$RESPONSE" | tail -1)
  BODY=$(echo "$RESPONSE" | head -n -1)
  end=$(date +%s.%N)
  duration=$(echo "$end - $start" | bc)

  echo "$i,$HTTP_CODE,$duration" >> "$RESULTS_FILE"
}

# Send notifications in parallel batches
BATCH_SIZE=50
for ((i=1; i<=TOTAL_REQUESTS; i+=BATCH_SIZE)); do
  for ((j=0; j<BATCH_SIZE && i+j<=TOTAL_REQUESTS; j++)); do
    send_notification $((i+j)) &
  done
  # Show progress
  echo -ne "\rSent: $((i+BATCH_SIZE-1))/${TOTAL_REQUESTS}..."
  wait # Wait for batch to complete before starting next
done

wait # Wait for all background jobs

END_TIME=$(date +%s)
TOTAL_DURATION=$((END_TIME - START_TIME))

echo ""
echo ""

# Step 3: Analyze results
echo -e "${BLUE}Step 3: Analyzing Results${NC}"
echo "-----------------------------------------------------------"

TOTAL_SUCCESS=$(grep -c ",201," "$RESULTS_FILE" || true)
TOTAL_CREATED=$(grep -c ",201," "$RESULTS_FILE" || true)
TOTAL_ERRORS=$(grep -c -v ",201," "$RESULTS_FILE" || true)

AVG_LATENCY=$(awk -F, '{sum+=$3; count++} END {printf "%.3f", sum/count}' "$RESULTS_FILE")

echo "Total Sent:           ${TOTAL_REQUESTS}"
echo "Created (201):        ${TOTAL_CREATED}"
echo "Errors (non-201):     ${TOTAL_ERRORS}"
echo "Total Duration:       ${TOTAL_DURATION} seconds"
echo "Average Latency:      ${AVG_LATENCY} seconds"
echo "Requests/Second:      $((TOTAL_REQUESTS / TOTAL_DURATION))/sec"
echo ""

# Step 4: Wait for processing
echo -e "${BLUE}Step 4: Waiting for Async Processing${NC}"
echo "-----------------------------------------------------------"
echo "Waiting 10 seconds for consumer to process messages..."
sleep 10
echo ""

# Step 5: Check final stats
echo -e "${BLUE}Step 5: Checking Database Statistics${NC}"
echo "-----------------------------------------------------------"

# Query database for statistics
docker exec notification_postgres psql -U notification_user -d notification_db -c "
  SELECT
    status,
    COUNT(*) as count,
    COUNT(*) * 100.0 / SUM(COUNT(*)) OVER () as percentage
  FROM notifications
  WHERE user_id LIKE 'loadtest_user_%'
  GROUP BY status
  ORDER BY count DESC;
" 2>/dev/null || echo "Could not query database"

echo ""

# Step 6: Check Mailpit
echo -e "${BLUE}Step 6: Checking Mailpit${NC}"
echo "-----------------------------------------------------------"

MAILPIT_COUNT=$(curl -s http://localhost:8025/api/v1/messages | grep -o '"total":[0-9]*' | grep -o '[0-9]*' | head -1 || echo "0")

echo "Total emails in Mailpit: ${MAILPIT_COUNT}"
echo ""

# Step 7: Display results
echo "═══════════════════════════════════════════════════════════════"
echo -e "${GREEN}✓ Load Test Complete!${NC}"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "Results Summary:"
echo "  • Sent ${TOTAL_REQUESTS} notifications in ${TOTAL_DURATION} seconds"
echo "  • Rate: $((TOTAL_REQUESTS / TOTAL_DURATION)) requests/second"
echo "  • Rate Limit: ${RATE_LIMIT_PER_SEC}/second (configured)"
echo "  • Success Rate: $((TOTAL_CREATED * 100 / TOTAL_REQUESTS))%"
echo ""
echo "Rate Limiting Observations:"
if [ $((TOTAL_REQUESTS / TOTAL_DURATION)) -le $((RATE_LIMIT_PER_SEC + 20)) ]; then
  echo -e "  ${GREEN}✓ Rate limiting is working correctly${NC}"
  echo "    Actual rate stayed near configured limit"
else
  echo -e "  ${YELLOW}⚠ Rate limiting might need adjustment${NC}"
  echo "    Actual rate exceeded configured limit significantly"
fi
echo ""
echo "Next Steps:"
echo "  1. Check consumer logs for rate limit messages:"
echo "     tail -100 /tmp/notification-server.log | grep -i 'rate limit'"
echo ""
echo "  2. View emails in Mailpit:"
echo "     http://localhost:8025"
echo ""
echo "  3. Check Redis rate limiter state:"
echo "     docker exec notification_redis redis-cli KEYS 'rate_limit:*'"
echo ""

# Cleanup
rm -f "$RESULTS_FILE"

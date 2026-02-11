-- Add rate_limit_per_sec column to notification_channels table
ALTER TABLE notification_channels
ADD COLUMN rate_limit_per_sec INTEGER NOT NULL DEFAULT 0;

-- Add comment explaining the field
COMMENT ON COLUMN notification_channels.rate_limit_per_sec IS 'Maximum messages per second for this channel (0 = unlimited). Uses Redis token bucket algorithm.';

-- Update existing channels to have a default of 100 messages per second
UPDATE notification_channels
SET rate_limit_per_sec = 100
WHERE rate_limit_per_sec = 0;

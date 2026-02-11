-- Remove rate_limit_per_sec column from notification_channels table
ALTER TABLE notification_channels
DROP COLUMN IF EXISTS rate_limit_per_sec;

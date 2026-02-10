-- Drop trigger
DROP TRIGGER IF EXISTS update_notification_channels_updated_at ON notification_channels;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop indexes
DROP INDEX IF EXISTS idx_notification_channels_active_type;
DROP INDEX IF EXISTS idx_notification_channels_default_type;

-- Drop table
DROP TABLE IF EXISTS notification_channels;

-- Note: We don't drop the uuid-ossp extension as other tables might use it

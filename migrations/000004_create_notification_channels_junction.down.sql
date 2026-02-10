-- Drop junction table
DROP TRIGGER IF EXISTS update_notification_channels_notifications_updated_at ON notification_channels_notifications;
DROP INDEX IF EXISTS idx_ncn_notification_status;
DROP INDEX IF EXISTS idx_ncn_status;
DROP INDEX IF EXISTS idx_ncn_channel_id;
DROP INDEX IF EXISTS idx_ncn_notification_id;
DROP TABLE IF EXISTS notification_channels_notifications;

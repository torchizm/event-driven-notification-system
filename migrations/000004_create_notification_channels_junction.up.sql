-- Create junction table for many-to-many relationship between notifications and channels
CREATE TABLE IF NOT EXISTS notification_channels_notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    notification_id UUID NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
    channel_id UUID NOT NULL REFERENCES notification_channels(id) ON DELETE RESTRICT,
    recipients JSONB NOT NULL DEFAULT '{}',
    status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sending', 'sent', 'failed', 'retrying')),
    sent_at TIMESTAMP,
    failed_at TIMESTAMP,
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(notification_id, channel_id)
);

-- Create indexes for efficient queries
CREATE INDEX idx_ncn_notification_id ON notification_channels_notifications(notification_id);
CREATE INDEX idx_ncn_channel_id ON notification_channels_notifications(channel_id);
CREATE INDEX idx_ncn_status ON notification_channels_notifications(status);
CREATE INDEX idx_ncn_notification_status ON notification_channels_notifications(notification_id, status);

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_notification_channels_notifications_updated_at
    BEFORE UPDATE ON notification_channels_notifications
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

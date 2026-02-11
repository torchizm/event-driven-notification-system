-- Add back user_id column
ALTER TABLE notifications
ADD COLUMN user_id VARCHAR(255);

-- Add back user_id index
CREATE INDEX idx_notifications_user_id ON notifications(user_id, created_at DESC);

-- Add comment
COMMENT ON COLUMN notifications.user_id IS 'User identifier (external reference)';

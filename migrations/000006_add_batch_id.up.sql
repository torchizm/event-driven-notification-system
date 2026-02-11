-- Add batch_id column to notifications table
ALTER TABLE notifications
ADD COLUMN batch_id UUID NULL;

-- Add index for batch_id queries
CREATE INDEX idx_notifications_batch_id ON notifications(batch_id) WHERE batch_id IS NOT NULL;

-- Add comment
COMMENT ON COLUMN notifications.batch_id IS 'Optional batch ID for grouping related notifications together';

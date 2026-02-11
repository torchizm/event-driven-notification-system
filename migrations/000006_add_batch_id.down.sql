-- Remove batch_id index
DROP INDEX IF EXISTS idx_notifications_batch_id;

-- Remove batch_id column
ALTER TABLE notifications
DROP COLUMN IF EXISTS batch_id;

-- Remove user_id column from notifications table
ALTER TABLE notifications
DROP COLUMN IF EXISTS user_id;

-- Remove user_id index
DROP INDEX IF EXISTS idx_notifications_user_id;

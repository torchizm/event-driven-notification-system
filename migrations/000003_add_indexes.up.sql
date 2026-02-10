-- Index for status + priority (event processing - find pending notifications to process)
CREATE INDEX idx_notifications_status_priority
    ON notifications (status, priority DESC, created_at ASC)
    WHERE status IN ('pending', 'retrying');

-- Index for user_id + created_at (user notification history)
CREATE INDEX idx_notifications_user_created
    ON notifications (user_id, created_at DESC);

-- Index for channel_id + status (channel monitoring and analytics)
CREATE INDEX idx_notifications_channel_status
    ON notifications (channel_id, status, created_at DESC);

-- Index for failed notifications (retry and error analysis)
CREATE INDEX idx_notifications_failed
    ON notifications (status, failed_at DESC)
    WHERE status = 'failed';

-- Index for scheduled notifications (scheduled job processing)
CREATE INDEX idx_notifications_scheduled
    ON notifications (scheduled_at ASC)
    WHERE status = 'pending' AND scheduled_at IS NOT NULL;

-- Index for external_id lookups (webhook callbacks, provider tracking)
CREATE INDEX idx_notifications_external_id
    ON notifications (external_id)
    WHERE external_id IS NOT NULL;

-- Index for type-based queries
CREATE INDEX idx_notifications_type
    ON notifications (type, created_at DESC);

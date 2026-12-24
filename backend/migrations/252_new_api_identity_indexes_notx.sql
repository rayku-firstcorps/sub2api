CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_new_api_user_id
    ON usage_logs (new_api_user_id, created_at DESC)
    WHERE new_api_user_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_usage_logs_new_api_request_id
    ON usage_logs (new_api_request_id, created_at DESC)
    WHERE new_api_request_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_ops_error_logs_new_api_user_id
    ON ops_error_logs (new_api_user_id, created_at DESC)
    WHERE new_api_user_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_ops_error_logs_new_api_request_id
    ON ops_error_logs (new_api_request_id, created_at DESC)
    WHERE new_api_request_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_keyword_filter_logs_new_api_user_id
    ON keyword_filter_logs (new_api_user_id, created_at DESC)
    WHERE new_api_user_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_keyword_filter_logs_new_api_request_id
    ON keyword_filter_logs (new_api_request_id, created_at DESC)
    WHERE new_api_request_id IS NOT NULL;

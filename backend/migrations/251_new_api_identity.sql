-- Verified relay metadata only. Existing logs and direct requests have no external identity.
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS new_api_user_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_token_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_request_id VARCHAR(64);

ALTER TABLE ops_error_logs
    ADD COLUMN IF NOT EXISTS new_api_user_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_token_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_request_id VARCHAR(64);

ALTER TABLE keyword_filter_logs
    ADD COLUMN IF NOT EXISTS new_api_user_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_token_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_request_id VARCHAR(64);

-- Batch usage is settled after the submitting HTTP request has completed.
ALTER TABLE batch_image_jobs
    ADD COLUMN IF NOT EXISTS new_api_user_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_token_id BIGINT,
    ADD COLUMN IF NOT EXISTS new_api_request_id VARCHAR(64);

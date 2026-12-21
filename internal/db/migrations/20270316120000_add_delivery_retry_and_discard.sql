-- +goose Up
-- +goose StatementBegin
-- when an admin asked for a work item email to be tried again, which starts over how long it stays worth sending
ALTER TABLE thunderdome.notification ADD COLUMN email_retry_date timestamp with time zone;

-- when an admin gave up on a feedback email, which is kept but no longer sent
ALTER TABLE thunderdome.feedback_notification ADD COLUMN discarded_at timestamp with time zone;

-- work item emails the sender gave up on without trying, as there was nothing left to send, haven't failed
UPDATE thunderdome.notification SET email_pending = false
WHERE email_pending AND email_attempts >= 5 AND email_last_error = '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.notification DROP COLUMN IF EXISTS email_retry_date;
ALTER TABLE thunderdome.feedback_notification DROP COLUMN IF EXISTS discarded_at;
-- +goose StatementEnd

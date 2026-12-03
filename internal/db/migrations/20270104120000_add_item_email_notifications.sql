-- +goose Up
-- +goose StatementBegin
-- a work item notification that is to be emailed is kept pending until it was sent, and given up on after enough tries
ALTER TABLE thunderdome.notification
    ADD COLUMN email_pending boolean NOT NULL DEFAULT false,
    ADD COLUMN email_attempts integer NOT NULL DEFAULT 0,
    ADD COLUMN email_last_attempt_date timestamp with time zone,
    ADD COLUMN email_last_error character varying(500) NOT NULL DEFAULT '';

CREATE INDEX notification_email_pending_idx ON thunderdome.notification (created_date) WHERE email_pending;

-- what a person wants emailed about work items, those without a row get everything
CREATE TABLE thunderdome.user_item_email_preference (
    user_id uuid NOT NULL PRIMARY KEY REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    assigned boolean NOT NULL DEFAULT true,
    mentioned boolean NOT NULL DEFAULT true,
    watched boolean NOT NULL DEFAULT true,
    replies boolean NOT NULL DEFAULT true,
    updated_date timestamp with time zone NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.user_item_email_preference;
DROP INDEX IF EXISTS thunderdome.notification_email_pending_idx;
ALTER TABLE thunderdome.notification
    DROP COLUMN IF EXISTS email_pending,
    DROP COLUMN IF EXISTS email_attempts,
    DROP COLUMN IF EXISTS email_last_attempt_date,
    DROP COLUMN IF EXISTS email_last_error;
-- +goose StatementEnd

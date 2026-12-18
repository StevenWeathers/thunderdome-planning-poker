-- +goose Up
-- +goose StatementBegin

-- a cycle takes drafts and submissions until it is closed
ALTER TABLE thunderdome.review_cycle ADD COLUMN closed_date TIMESTAMPTZ;

ALTER TABLE thunderdome.review_pairing
    ADD COLUMN answers JSONB,
    ADD COLUMN saved_date TIMESTAMPTZ,
    -- counts saves, so that an old copy of a draft can't replace a newer one
    ADD COLUMN revision INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN submitted_date TIMESTAMPTZ,
    ADD COLUMN due_reminded_date TIMESTAMPTZ,
    ADD COLUMN overdue_reminded_date TIMESTAMPTZ;

-- what someone wrote about others is kept, without their name, when their account is deleted
ALTER TABLE thunderdome.review_pairing ALTER COLUMN reviewer_id DROP NOT NULL;
ALTER TABLE thunderdome.review_pairing DROP CONSTRAINT review_pairing_reviewer_id_fkey;
ALTER TABLE thunderdome.review_pairing ADD CONSTRAINT review_pairing_reviewer_id_fkey
    FOREIGN KEY (reviewer_id) REFERENCES thunderdome.users(id) ON DELETE SET NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DELETE FROM thunderdome.review_pairing WHERE reviewer_id IS NULL;
ALTER TABLE thunderdome.review_pairing DROP CONSTRAINT review_pairing_reviewer_id_fkey;
ALTER TABLE thunderdome.review_pairing ADD CONSTRAINT review_pairing_reviewer_id_fkey
    FOREIGN KEY (reviewer_id) REFERENCES thunderdome.users(id) ON DELETE CASCADE;
ALTER TABLE thunderdome.review_pairing ALTER COLUMN reviewer_id SET NOT NULL;
ALTER TABLE thunderdome.review_pairing
    DROP COLUMN answers, DROP COLUMN saved_date, DROP COLUMN revision, DROP COLUMN submitted_date,
    DROP COLUMN due_reminded_date, DROP COLUMN overdue_reminded_date;
ALTER TABLE thunderdome.review_cycle DROP COLUMN closed_date;

-- +goose StatementEnd

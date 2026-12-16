-- +goose Up
-- A page is verified by someone until a day, or with no end. verified_length is how long the page was then, to tell how
-- far later edits have gone. The two notified columns hold the verified_until the owner was last told was near and was
-- reached, so that they are told once for each.
ALTER TABLE thunderdome.wiki_page
    ADD COLUMN verified_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN verified_at TIMESTAMPTZ,
    ADD COLUMN verified_until DATE,
    ADD COLUMN verified_length INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN verify_soon_notified_for DATE,
    ADD COLUMN verify_expired_notified_for DATE;

CREATE INDEX wiki_page_verified_until_idx ON thunderdome.wiki_page (verified_until)
    WHERE verified_at IS NOT NULL AND verified_until IS NOT NULL AND deleted_at IS NULL;

-- Settings of a wiki. A save that changes a verified page's length by more than verify_clear_chars clears its
-- verification, and none does when it is null. verify_requires_approval has a page verified only while its sign off
-- is approved.
ALTER TABLE thunderdome.wiki
    ADD COLUMN verify_clear_chars INTEGER CONSTRAINT wiki_verify_clear_chars_check CHECK (verify_clear_chars BETWEEN 0 AND 10000),
    ADD COLUMN verify_requires_approval BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE thunderdome.wiki
    DROP COLUMN verify_requires_approval,
    DROP COLUMN verify_clear_chars;
DROP INDEX thunderdome.wiki_page_verified_until_idx;
ALTER TABLE thunderdome.wiki_page
    DROP COLUMN verify_expired_notified_for,
    DROP COLUMN verify_soon_notified_for,
    DROP COLUMN verified_length,
    DROP COLUMN verified_until,
    DROP COLUMN verified_at,
    DROP COLUMN verified_by;

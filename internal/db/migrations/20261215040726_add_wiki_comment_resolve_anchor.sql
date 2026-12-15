-- +goose Up
-- a thread is done when its first comment is resolved, and one can be about the text it quotes. The quote and a little
-- of what is around it are kept so the text can be found again after the page changes, and a comment whose text is
-- gone is shown without one rather than lost.
ALTER TABLE thunderdome.wiki_page_comment
    ADD COLUMN resolved_at TIMESTAMPTZ,
    ADD COLUMN resolved_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN anchor_quote TEXT,
    ADD COLUMN anchor_prefix TEXT,
    ADD COLUMN anchor_suffix TEXT;

-- +goose Down
ALTER TABLE thunderdome.wiki_page_comment
    DROP COLUMN anchor_suffix,
    DROP COLUMN anchor_prefix,
    DROP COLUMN anchor_quote,
    DROP COLUMN resolved_by,
    DROP COLUMN resolved_at;

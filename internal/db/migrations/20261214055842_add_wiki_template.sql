-- +goose Up
-- what a new page of a wiki can start with, copied from a page of it
CREATE TABLE thunderdome.wiki_template (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    name VARCHAR(60) NOT NULL,
    format TEXT NOT NULL DEFAULT 'rich' CHECK (format IN ('rich', 'markdown')),
    markdown TEXT NOT NULL DEFAULT '',
    body_html TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX wiki_template_name_idx ON thunderdome.wiki_template (wiki_id, lower(name));

-- +goose Down
DROP TABLE thunderdome.wiki_template;

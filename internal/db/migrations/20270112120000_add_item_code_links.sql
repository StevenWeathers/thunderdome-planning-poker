-- +goose Up
-- +goose StatementBegin
-- commits and pull requests, from any code host, that mention a work item
CREATE TABLE thunderdome.project_item_code_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('commit', 'pullRequest')),
    repository TEXT NOT NULL DEFAULT '',
    reference TEXT NOT NULL,
    url TEXT NOT NULL,
    title TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT '' CHECK (status IN ('', 'open', 'merged', 'closed')),
    author TEXT NOT NULL DEFAULT '',
    branch TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (item_id, kind, repository, reference)
);

CREATE INDEX idx_project_item_code_link_item_id ON thunderdome.project_item_code_link(item_id, created_at);

-- the secret a code host proves it knows when it tells a project of a commit or pull request, it is kept encrypted
-- because signatures can only be checked with the secret itself
CREATE TABLE thunderdome.project_code_webhook (
    project_id UUID PRIMARY KEY REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    secret TEXT NOT NULL,
    secret_version INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_code_webhook;
DROP TABLE thunderdome.project_item_code_link;
DELETE FROM thunderdome.project_item_history WHERE field = 'codeLinks';
-- +goose StatementEnd

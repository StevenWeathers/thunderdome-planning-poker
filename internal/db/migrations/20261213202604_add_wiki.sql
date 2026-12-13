-- +goose Up
-- +goose StatementBegin
-- a wiki belongs to one organization, department, team or project, and its access is that owner's
CREATE TABLE thunderdome.wiki (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID UNIQUE REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID UNIQUE REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID UNIQUE REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    project_id UUID UNIQUE REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT wiki_owner_check CHECK (num_nonnulls(organization_id, department_id, team_id, project_id) = 1)
);

CREATE TABLE thunderdome.wiki_page (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    wiki_id UUID NOT NULL REFERENCES thunderdome.wiki(id) ON DELETE CASCADE,
    parent_id UUID,
    position INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL,
    body_html TEXT NOT NULL DEFAULT '',
    -- goes up with each save, which must say the one it started from
    version INTEGER NOT NULL DEFAULT 1,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    -- set while the page is in the trash
    deleted_at TIMESTAMPTZ,
    UNIQUE (wiki_id, id),
    -- a page's parent is in the same wiki
    FOREIGN KEY (wiki_id, parent_id) REFERENCES thunderdome.wiki_page(wiki_id, id) ON DELETE CASCADE
);

CREATE INDEX wiki_page_tree_idx ON thunderdome.wiki_page (wiki_id, parent_id, position) WHERE deleted_at IS NULL;

-- what a page was after each save of it
CREATE TABLE thunderdome.wiki_page_version (
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    title TEXT NOT NULL,
    body_html TEXT NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (page_id, version)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.wiki_page_version;
DROP TABLE thunderdome.wiki_page;
DROP TABLE thunderdome.wiki;
-- +goose StatementEnd

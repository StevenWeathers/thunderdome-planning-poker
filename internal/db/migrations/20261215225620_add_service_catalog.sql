-- +goose Up
-- +goose StatementBegin

-- A service of the catalog belongs to exactly one team, department or organization.
CREATE TABLE thunderdome.catalog_service (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    lifecycle VARCHAR(20) NOT NULL DEFAULT 'experimental',
    -- 1 is the most critical, 0 is not set
    tier SMALLINT NOT NULL DEFAULT 0,
    -- the team that owns the service, which is not the owner of the catalog entry. It is left empty when it is lost.
    owner_team_id UUID REFERENCES thunderdome.team(id) ON DELETE SET NULL,
    labels TEXT[] NOT NULL DEFAULT '{}',
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_catalog_service_owner CHECK (num_nonnulls(team_id, department_id, organization_id) = 1),
    CONSTRAINT check_catalog_service_lifecycle CHECK (lifecycle IN ('experimental', 'production', 'deprecated')),
    CONSTRAINT check_catalog_service_tier CHECK (tier BETWEEN 0 AND 4)
);

-- names are unique within the owner, ignoring case
CREATE UNIQUE INDEX catalog_service_team_name_unique ON thunderdome.catalog_service (team_id, LOWER(name))
    WHERE team_id IS NOT NULL;
CREATE UNIQUE INDEX catalog_service_department_name_unique ON thunderdome.catalog_service (department_id, LOWER(name))
    WHERE department_id IS NOT NULL;
CREATE UNIQUE INDEX catalog_service_organization_name_unique ON thunderdome.catalog_service (organization_id, LOWER(name))
    WHERE organization_id IS NOT NULL;
CREATE INDEX catalog_service_owner_team_idx ON thunderdome.catalog_service (owner_team_id)
    WHERE owner_team_id IS NOT NULL;
CREATE INDEX catalog_service_labels_idx ON thunderdome.catalog_service USING GIN (labels);

-- where a service's code, dashboards and the like are
CREATE TABLE thunderdome.catalog_service_link (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    kind VARCHAR(20) NOT NULL,
    name VARCHAR(100) NOT NULL,
    url TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    CONSTRAINT check_catalog_service_link_kind CHECK (kind IN ('repository', 'dashboard', 'on_call', 'documentation', 'other'))
);

CREATE INDEX catalog_service_link_service_idx ON thunderdome.catalog_service_link (service_id, position);

-- a service depends on another, which is used by it
CREATE TABLE thunderdome.catalog_service_dependency (
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    depends_on_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    PRIMARY KEY (service_id, depends_on_id),
    CONSTRAINT check_catalog_service_dependency_self CHECK (service_id <> depends_on_id)
);

CREATE INDEX catalog_service_dependency_used_by_idx ON thunderdome.catalog_service_dependency (depends_on_id);

-- the projects that work on a service, and the wiki pages, work items and releases that are about it
CREATE TABLE thunderdome.catalog_service_project (
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (service_id, project_id)
);

CREATE INDEX catalog_service_project_project_idx ON thunderdome.catalog_service_project (project_id);

CREATE TABLE thunderdome.catalog_service_wiki_page (
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    page_id UUID NOT NULL REFERENCES thunderdome.wiki_page(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (service_id, page_id)
);

CREATE INDEX catalog_service_wiki_page_page_idx ON thunderdome.catalog_service_wiki_page (page_id);

CREATE TABLE thunderdome.catalog_service_item (
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (service_id, item_id)
);

CREATE INDEX catalog_service_item_item_idx ON thunderdome.catalog_service_item (item_id);

CREATE TABLE thunderdome.catalog_service_release (
    service_id UUID NOT NULL REFERENCES thunderdome.catalog_service(id) ON DELETE CASCADE,
    release_id UUID NOT NULL REFERENCES thunderdome.project_release(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (service_id, release_id)
);

CREATE INDEX catalog_service_release_release_idx ON thunderdome.catalog_service_release (release_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.catalog_service_release;
DROP TABLE IF EXISTS thunderdome.catalog_service_item;
DROP TABLE IF EXISTS thunderdome.catalog_service_wiki_page;
DROP TABLE IF EXISTS thunderdome.catalog_service_project;
DROP TABLE IF EXISTS thunderdome.catalog_service_dependency;
DROP TABLE IF EXISTS thunderdome.catalog_service_link;
DROP TABLE IF EXISTS thunderdome.catalog_service;

-- +goose StatementEnd

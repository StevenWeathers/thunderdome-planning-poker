-- +goose Up
-- Positions an organization describes its members with (CTO, Mentor), unrelated to their access control role.

-- The roles every organization starts with, copied to each one so that it can change its own
CREATE TABLE IF NOT EXISTS thunderdome.organization_role_default (
    position INT PRIMARY KEY,
    name VARCHAR(128) NOT NULL,
    role_group VARCHAR(64) NOT NULL,
    kind VARCHAR(16) NOT NULL,
    can_request_feedback BOOLEAN NOT NULL,
    can_write_reviews BOOLEAN NOT NULL,
    review_access VARCHAR(16) NOT NULL
);

INSERT INTO thunderdome.organization_role_default
    (position, name, role_group, kind, can_request_feedback, can_write_reviews, review_access)
VALUES
    (1, 'CEO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (2, 'CTO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (3, 'COO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (4, 'CFO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (5, 'CPO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (6, 'CIO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (7, 'CISO', 'Executive', 'reporting', TRUE, TRUE, 'direct'),
    (8, 'VP of Engineering', 'Senior leadership', 'reporting', TRUE, TRUE, 'direct'),
    (9, 'VP of Product', 'Senior leadership', 'reporting', TRUE, TRUE, 'direct'),
    (10, 'VP of Design', 'Senior leadership', 'reporting', TRUE, TRUE, 'direct'),
    (11, 'Director', 'Senior leadership', 'reporting', TRUE, TRUE, 'direct'),
    (12, 'Manager', 'People leads', 'reporting', TRUE, TRUE, 'direct'),
    (13, 'Engineering Manager', 'People leads', 'reporting', TRUE, TRUE, 'direct'),
    (14, 'Product Manager', 'People leads', 'reporting', TRUE, TRUE, 'direct'),
    (15, 'Design Manager', 'People leads', 'reporting', TRUE, TRUE, 'direct'),
    (16, 'Team Lead', 'People leads', 'reporting', TRUE, TRUE, 'direct'),
    (17, 'Tech Lead', 'Delivery', 'reporting', FALSE, FALSE, 'none'),
    (18, 'Program Manager', 'Delivery', 'reporting', FALSE, FALSE, 'none'),
    (19, 'Project Manager', 'Delivery', 'reporting', FALSE, FALSE, 'none'),
    (20, 'Scrum Master', 'Delivery', 'reporting', FALSE, FALSE, 'none'),
    (21, 'Agile Coach', 'Delivery', 'reporting', TRUE, FALSE, 'none'),
    (22, 'Staff Engineer', 'Senior individual contributors', 'reporting', FALSE, FALSE, 'none'),
    (23, 'Principal Engineer', 'Senior individual contributors', 'reporting', FALSE, FALSE, 'none'),
    (24, 'Architect', 'Senior individual contributors', 'reporting', FALSE, FALSE, 'none'),
    (25, 'Sponsor', 'Support', 'support', TRUE, FALSE, 'none'),
    (26, 'Advisor', 'Support', 'support', TRUE, FALSE, 'none'),
    (27, 'Mentor', 'Support', 'support', TRUE, FALSE, 'none'),
    (28, 'People Partner (HR)', 'Support', 'support', FALSE, FALSE, 'none')
ON CONFLICT (position) DO NOTHING;

CREATE TABLE IF NOT EXISTS thunderdome.organization_role (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    role_group VARCHAR(64) NOT NULL DEFAULT '',
    kind VARCHAR(16) NOT NULL DEFAULT 'reporting',
    position INT NOT NULL DEFAULT 0,
    can_request_feedback BOOLEAN NOT NULL DEFAULT FALSE,
    can_write_reviews BOOLEAN NOT NULL DEFAULT FALSE,
    review_access VARCHAR(16) NOT NULL DEFAULT 'none',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_organization_role_kind CHECK (kind IN ('reporting', 'support')),
    CONSTRAINT check_organization_role_review_access CHECK (review_access IN ('none', 'direct', 'all')),
    CONSTRAINT check_organization_role_support_reach CHECK (kind <> 'support' OR review_access <> 'all')
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_role_name_uidx
    ON thunderdome.organization_role (organization_id, lower(name));

INSERT INTO thunderdome.organization_role
    (organization_id, name, role_group, kind, position, can_request_feedback, can_write_reviews, review_access)
SELECT o.id, d.name, d.role_group, d.kind, d.position, d.can_request_feedback, d.can_write_reviews, d.review_access
FROM thunderdome.organization o
CROSS JOIN thunderdome.organization_role_default d
ON CONFLICT DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS thunderdome.organization_role;
DROP TABLE IF EXISTS thunderdome.organization_role_default;

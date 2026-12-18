-- +goose Up
-- +goose StatementBegin

-- a periodic review. It stays with its organization when the department or team that ran it is deleted.
CREATE TABLE thunderdome.review_cycle (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE SET NULL,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE SET NULL,
    -- what set it up, kept when the department or team is gone so that it doesn't widen to the organization
    scope VARCHAR(16) NOT NULL CHECK (scope IN ('organization', 'department', 'team')),
    name VARCHAR(100) NOT NULL,
    period_kind VARCHAR(16) NOT NULL CHECK (period_kind IN ('quarter', 'midYear', 'annual', 'custom')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    -- when each kind of review it runs is due, by kind
    due_dates JSONB NOT NULL,
    -- the questions as they were when it was set up, and where they came from
    template_id UUID REFERENCES thunderdome.review_template(id) ON DELETE SET NULL,
    template_version INTEGER,
    content JSONB NOT NULL,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (department_id IS NULL OR team_id IS NULL),
    CHECK (end_date >= start_date)
);
CREATE INDEX review_cycle_organization_idx ON thunderdome.review_cycle(organization_id);
CREATE INDEX review_cycle_department_idx ON thunderdome.review_cycle(department_id);
CREATE INDEX review_cycle_team_idx ON thunderdome.review_cycle(team_id);

-- who writes a review of whom
CREATE TABLE thunderdome.review_pairing (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cycle_id UUID NOT NULL REFERENCES thunderdome.review_cycle(id) ON DELETE CASCADE,
    review_type VARCHAR(16) NOT NULL CHECK (review_type IN ('self', 'reporting', 'peer', 'upward')),
    reviewer_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    UNIQUE (cycle_id, review_type, reviewer_id, subject_id),
    CHECK ((review_type = 'self') = (reviewer_id = subject_id))
);
CREATE INDEX review_pairing_reviewer_idx ON thunderdome.review_pairing(reviewer_id);
CREATE INDEX review_pairing_subject_idx ON thunderdome.review_pairing(subject_id);

CREATE TABLE thunderdome.review_cycle_hr_reviewer (
    cycle_id UUID NOT NULL REFERENCES thunderdome.review_cycle(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    PRIMARY KEY (cycle_id, user_id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.review_cycle_hr_reviewer;
DROP TABLE IF EXISTS thunderdome.review_pairing;
DROP TABLE IF EXISTS thunderdome.review_cycle;

-- +goose StatementEnd

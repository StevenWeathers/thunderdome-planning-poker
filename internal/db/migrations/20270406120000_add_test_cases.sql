-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.test_folder (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES thunderdome.test_folder(id) ON DELETE SET NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX test_folder_project_idx ON thunderdome.test_folder (project_id);
CREATE INDEX test_folder_parent_idx ON thunderdome.test_folder (parent_id);

CREATE TABLE thunderdome.test_case (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    folder_id UUID REFERENCES thunderdome.test_folder(id) ON DELETE SET NULL,
    title VARCHAR(256) NOT NULL,
    -- sanitized HTML, as are the action and expected result of each step
    preconditions TEXT NOT NULL DEFAULT '',
    steps JSONB NOT NULL DEFAULT '[]',
    priority VARCHAR(10) NOT NULL DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    -- names of the project's labels, as work items hold them
    labels TEXT[] NOT NULL DEFAULT '{}',
    -- goes up each time what a tester reads changes
    revision INTEGER NOT NULL DEFAULT 1,
    archived_at TIMESTAMPTZ,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX test_case_project_idx ON thunderdome.test_case (project_id);
CREATE INDEX test_case_folder_idx ON thunderdome.test_case (folder_id);
CREATE INDEX test_case_created_by_idx ON thunderdome.test_case (created_by);

-- tests are opt in: features are on unless listed as turned off, so list it for what already exists
INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
SELECT id, 'tests' FROM thunderdome.project
ON CONFLICT DO NOTHING;

UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', CASE
        WHEN jsonb_typeof(content->'disabledFeatures') = 'array' THEN content->'disabledFeatures'
        ELSE '[]'::jsonb
    END || '"tests"'::jsonb)
WHERE NOT COALESCE(content->'disabledFeatures' ? 'tests', FALSE);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.project_disabled_feature WHERE feature = 'tests';
UPDATE thunderdome.project_template
SET content = jsonb_set(content, '{disabledFeatures}', (content->'disabledFeatures') - 'tests')
WHERE content->'disabledFeatures' ? 'tests';
DROP TABLE thunderdome.test_case;
DROP TABLE thunderdome.test_folder;
-- +goose StatementEnd

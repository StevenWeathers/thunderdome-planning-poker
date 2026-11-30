-- +goose Up
-- +goose StatementBegin
-- item keys are numbered per project and never reused
ALTER TABLE thunderdome.project ADD COLUMN last_item_number INTEGER NOT NULL DEFAULT 0;

-- ranks are fractional index keys (internal/fracdex), which grow and only sort correctly byte by byte
ALTER TABLE thunderdome.project_item
    ALTER COLUMN rank TYPE TEXT COLLATE "C",
    ADD CONSTRAINT project_item_project_id_rank_key UNIQUE (project_id, rank),
    ALTER COLUMN start_date TYPE DATE USING (start_date AT TIME ZONE 'UTC')::date,
    ALTER COLUMN end_date TYPE DATE USING (end_date AT TIME ZONE 'UTC')::date;

CREATE INDEX idx_project_item_parent_id ON thunderdome.project_item(parent_id);

-- deleting a department or organization removes its custom types and statuses before the cascade reaches the items
-- using them, so those references are checked at commit
ALTER TABLE thunderdome.project_item
    ALTER CONSTRAINT project_item_type_id_fkey DEFERRABLE INITIALLY DEFERRED;
ALTER TABLE thunderdome.project_item
    ALTER CONSTRAINT project_item_status_id_fkey DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE thunderdome.project_item_assignee (
    item_id UUID NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (item_id, user_id)
);

CREATE INDEX idx_project_item_assignee_user_id ON thunderdome.project_item_assignee(user_id);

-- custom keys are derived from names in any language, so they are as long as a name and not limited to a to z
ALTER TABLE thunderdome.item_type
    DROP CONSTRAINT IF EXISTS item_type_type_key_check,
    ALTER COLUMN type_key TYPE VARCHAR(50),
    -- 0 epic, 1 standard, 2 sub-task. An item's parent is one level above it
    ADD COLUMN hierarchy_level SMALLINT NOT NULL DEFAULT 1 CHECK (hierarchy_level BETWEEN 0 AND 2);
ALTER TABLE thunderdome.item_status ALTER COLUMN status_key TYPE VARCHAR(50);
ALTER TABLE thunderdome.item_priority ALTER COLUMN priority_key TYPE VARCHAR(50);

UPDATE thunderdome.item_type SET
    hierarchy_level = CASE type_key WHEN 'epic' THEN 0 WHEN 'sub-task' THEN 2 ELSE 1 END,
    color = (CASE type_key
        WHEN 'epic' THEN 'purple'
        WHEN 'story' THEN 'green'
        WHEN 'spike' THEN 'amber'
        WHEN 'bug' THEN 'red'
        WHEN 'task' THEN 'blue'
        WHEN 'sub-task' THEN 'sky'
    END)::thunderdome.color_type
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;

-- space out the global ordering values so custom entries can go between them
UPDATE thunderdome.item_status SET
    sort_order = sort_order * 10,
    color = (CASE status_key
        WHEN 'not-started' THEN 'violet'
        WHEN 'backlog' THEN 'indigo'
        WHEN 'to-do' THEN 'blue'
        WHEN 'in-progress' THEN 'amber'
        WHEN 'in-review' THEN 'cyan'
        WHEN 'blocked' THEN 'red'
        WHEN 'done' THEN 'green'
        WHEN 'completed' THEN 'emerald'
        WHEN 'canceled' THEN 'rose'
        WHEN 'wont-do' THEN 'pink'
        WHEN 'duplicate' THEN 'fuchsia'
    END)::thunderdome.color_type
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;

UPDATE thunderdome.item_priority SET
    priority_level = priority_level * 10,
    color = (CASE priority_key
        WHEN 'lowest' THEN 'sky'
        WHEN 'low' THEN 'teal'
        WHEN 'medium' THEN 'yellow'
        WHEN 'high' THEN 'orange'
        WHEN 'highest' THEN 'red'
        WHEN 'urgent' THEN 'rose'
        WHEN 'blocker' THEN 'pink'
    END)::thunderdome.color_type
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;

-- every status is to do, in progress or done, which also says whether it completes an item
ALTER TABLE thunderdome.item_status
    ADD COLUMN category VARCHAR(16) NOT NULL DEFAULT 'todo' CHECK (category IN ('todo', 'in_progress', 'done'));
UPDATE thunderdome.item_status SET category = CASE
    WHEN is_final THEN 'done'
    WHEN status_key IN ('in-progress', 'in-review', 'blocked') THEN 'in_progress'
    ELSE 'todo'
END;
ALTER TABLE thunderdome.item_status DROP COLUMN is_final;

-- entries an organization, department or team has stopped offering, for itself and everything under it
CREATE TABLE thunderdome.item_lookup_hidden (
    type_id UUID REFERENCES thunderdome.item_type(id) ON DELETE CASCADE,
    status_id UUID REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    priority_id UUID REFERENCES thunderdome.item_priority(id) ON DELETE CASCADE,
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT item_lookup_hidden_one_entry CHECK (num_nonnulls(type_id, status_id, priority_id) = 1),
    CONSTRAINT item_lookup_hidden_one_owner CHECK (
        (team_id IS NOT NULL AND organization_id IS NULL AND department_id IS NULL) OR
        (team_id IS NULL AND organization_id IS NOT NULL)
    ),
    CONSTRAINT item_lookup_hidden_unique
        UNIQUE NULLS NOT DISTINCT (type_id, status_id, priority_id, organization_id, department_id, team_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- the widened key columns are left as they are, custom keys may not fit the old ones
DROP TABLE thunderdome.item_lookup_hidden;

ALTER TABLE thunderdome.item_status ADD COLUMN is_final BOOLEAN DEFAULT false;
UPDATE thunderdome.item_status SET is_final = category = 'done';
ALTER TABLE thunderdome.item_status DROP COLUMN category;

UPDATE thunderdome.item_priority SET priority_level = priority_level / 10, color = NULL
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;
UPDATE thunderdome.item_status SET sort_order = sort_order / 10, color = NULL
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;
UPDATE thunderdome.item_type SET color = NULL
WHERE organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;

ALTER TABLE thunderdome.item_type
    DROP COLUMN hierarchy_level,
    ADD CONSTRAINT item_type_type_key_check CHECK (type_key ~ '^[a-z_-]+$') NOT VALID;

DROP TABLE thunderdome.project_item_assignee;
DROP INDEX thunderdome.idx_project_item_parent_id;

ALTER TABLE thunderdome.project_item ALTER CONSTRAINT project_item_type_id_fkey NOT DEFERRABLE;
ALTER TABLE thunderdome.project_item ALTER CONSTRAINT project_item_status_id_fkey NOT DEFERRABLE;

ALTER TABLE thunderdome.project_item
    DROP CONSTRAINT project_item_project_id_rank_key,
    ALTER COLUMN rank TYPE VARCHAR(16) USING left(rank, 16),
    ALTER COLUMN start_date TYPE TIMESTAMPTZ USING start_date::timestamp AT TIME ZONE 'UTC',
    ALTER COLUMN end_date TYPE TIMESTAMPTZ USING end_date::timestamp AT TIME ZONE 'UTC';

ALTER TABLE thunderdome.project DROP COLUMN last_item_number;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Lets standalone and non department teams own item lookup rows, makes uniqueness apply when a scope column is NULL,
-- and stops item rows from blocking the deletion of the project, user, team or organization they belong to.
ALTER TABLE thunderdome.item_type
    DROP CONSTRAINT item_type_check,
    ADD CONSTRAINT item_type_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    DROP CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key,
    ADD CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key
        UNIQUE NULLS NOT DISTINCT (type_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_type_organization_id_fkey,
    ADD CONSTRAINT item_type_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_type_department_id_fkey,
    ADD CONSTRAINT item_type_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_type_team_id_fkey,
    ADD CONSTRAINT item_type_team_id_fkey
        FOREIGN KEY (team_id) REFERENCES thunderdome.team(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.item_status
    DROP CONSTRAINT item_status_check,
    ADD CONSTRAINT item_status_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    DROP CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key,
    ADD CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key
        UNIQUE NULLS NOT DISTINCT (status_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_status_organization_id_fkey,
    ADD CONSTRAINT item_status_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_status_department_id_fkey,
    ADD CONSTRAINT item_status_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_status_team_id_fkey,
    ADD CONSTRAINT item_status_team_id_fkey
        FOREIGN KEY (team_id) REFERENCES thunderdome.team(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.item_priority
    DROP CONSTRAINT item_priority_check,
    ADD CONSTRAINT item_priority_check CHECK (department_id IS NULL OR organization_id IS NOT NULL),
    DROP CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key,
    ADD CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key
        UNIQUE NULLS NOT DISTINCT (priority_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_priority_priority_level_organization_id_department_id__key,
    ADD CONSTRAINT item_priority_priority_level_organization_id_department_id__key
        UNIQUE NULLS NOT DISTINCT (priority_level, organization_id, department_id, team_id),
    DROP CONSTRAINT item_priority_organization_id_fkey,
    ADD CONSTRAINT item_priority_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_priority_department_id_fkey,
    ADD CONSTRAINT item_priority_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    DROP CONSTRAINT item_priority_team_id_fkey,
    ADD CONSTRAINT item_priority_team_id_fkey
        FOREIGN KEY (team_id) REFERENCES thunderdome.team(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.project_item
    ALTER COLUMN project_id SET NOT NULL,
    ALTER COLUMN created_by DROP NOT NULL,
    DROP CONSTRAINT project_item_project_id_fkey,
    ADD CONSTRAINT project_item_project_id_fkey
        FOREIGN KEY (project_id) REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    DROP CONSTRAINT project_item_parent_id_fkey,
    ADD CONSTRAINT project_item_parent_id_fkey
        FOREIGN KEY (parent_id) REFERENCES thunderdome.project_item(id) ON DELETE SET NULL,
    DROP CONSTRAINT project_item_priority_id_fkey,
    ADD CONSTRAINT project_item_priority_id_fkey
        FOREIGN KEY (priority_id) REFERENCES thunderdome.item_priority(id) ON DELETE SET NULL,
    DROP CONSTRAINT project_item_created_by_fkey,
    ADD CONSTRAINT project_item_created_by_fkey
        FOREIGN KEY (created_by) REFERENCES thunderdome.users(id) ON DELETE SET NULL;

ALTER TABLE thunderdome.project_user_invite
    ADD CONSTRAINT project_user_invite_role_check CHECK (role IN ('ADMIN', 'MEMBER'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_user_invite
    DROP CONSTRAINT project_user_invite_role_check;

ALTER TABLE thunderdome.project_item
    ALTER COLUMN project_id DROP NOT NULL,
    ALTER COLUMN created_by SET NOT NULL,
    DROP CONSTRAINT project_item_project_id_fkey,
    ADD CONSTRAINT project_item_project_id_fkey FOREIGN KEY (project_id) REFERENCES thunderdome.project(id),
    DROP CONSTRAINT project_item_parent_id_fkey,
    ADD CONSTRAINT project_item_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES thunderdome.project_item(id),
    DROP CONSTRAINT project_item_priority_id_fkey,
    ADD CONSTRAINT project_item_priority_id_fkey FOREIGN KEY (priority_id) REFERENCES thunderdome.item_priority(id),
    DROP CONSTRAINT project_item_created_by_fkey,
    ADD CONSTRAINT project_item_created_by_fkey FOREIGN KEY (created_by) REFERENCES thunderdome.users(id);

ALTER TABLE thunderdome.item_type
    DROP CONSTRAINT item_type_check,
    ADD CONSTRAINT item_type_check CHECK (
        (organization_id IS NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key,
    ADD CONSTRAINT item_type_type_key_organization_id_department_id_team_id_key
        UNIQUE (type_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_type_organization_id_fkey,
    ADD CONSTRAINT item_type_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id),
    DROP CONSTRAINT item_type_department_id_fkey,
    ADD CONSTRAINT item_type_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id),
    DROP CONSTRAINT item_type_team_id_fkey,
    ADD CONSTRAINT item_type_team_id_fkey FOREIGN KEY (team_id) REFERENCES thunderdome.team(id);

ALTER TABLE thunderdome.item_status
    DROP CONSTRAINT item_status_check,
    ADD CONSTRAINT item_status_check CHECK (
        (organization_id IS NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key,
    ADD CONSTRAINT item_status_status_key_organization_id_department_id_team_i_key
        UNIQUE (status_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_status_organization_id_fkey,
    ADD CONSTRAINT item_status_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id),
    DROP CONSTRAINT item_status_department_id_fkey,
    ADD CONSTRAINT item_status_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id),
    DROP CONSTRAINT item_status_team_id_fkey,
    ADD CONSTRAINT item_status_team_id_fkey FOREIGN KEY (team_id) REFERENCES thunderdome.team(id);

ALTER TABLE thunderdome.item_priority
    DROP CONSTRAINT item_priority_check,
    ADD CONSTRAINT item_priority_check CHECK (
        (organization_id IS NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NULL) OR
        (organization_id IS NOT NULL AND department_id IS NOT NULL AND team_id IS NOT NULL)
    ),
    DROP CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key,
    ADD CONSTRAINT item_priority_priority_key_organization_id_department_id_te_key
        UNIQUE (priority_key, organization_id, department_id, team_id),
    DROP CONSTRAINT item_priority_priority_level_organization_id_department_id__key,
    ADD CONSTRAINT item_priority_priority_level_organization_id_department_id__key
        UNIQUE (priority_level, organization_id, department_id, team_id),
    DROP CONSTRAINT item_priority_organization_id_fkey,
    ADD CONSTRAINT item_priority_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id),
    DROP CONSTRAINT item_priority_department_id_fkey,
    ADD CONSTRAINT item_priority_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id),
    DROP CONSTRAINT item_priority_team_id_fkey,
    ADD CONSTRAINT item_priority_team_id_fkey FOREIGN KEY (team_id) REFERENCES thunderdome.team(id);
-- +goose StatementEnd

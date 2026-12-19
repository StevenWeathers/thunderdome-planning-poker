-- +goose Up
-- A disable covers what is below it: an organization's covers its departments, teams and projects, and a
-- department's covers its teams and projects. It is worked out as it is read, so enabling someone restores what they
-- had and leaves the disables set lower down.
CREATE OR REPLACE VIEW thunderdome.active_department_user AS
SELECT m.department_id, m.user_id, m.role, m.created_date, m.updated_date, m.title, m.notes
FROM thunderdome.department_user m
WHERE m.disabled_date IS NULL
    AND NOT EXISTS (
        SELECT 1 FROM thunderdome.organization_department d
        JOIN thunderdome.organization_user o ON o.organization_id = d.organization_id
        WHERE d.id = m.department_id AND o.user_id = m.user_id AND o.disabled_date IS NOT NULL
    );

CREATE OR REPLACE VIEW thunderdome.active_team_user AS
SELECT m.team_id, m.user_id, m.role, m.created_date, m.updated_date, m.title, m.notes
FROM thunderdome.team_user m
WHERE m.disabled_date IS NULL
    AND NOT EXISTS (
        SELECT 1 FROM thunderdome.team t
        JOIN thunderdome.department_user d ON d.department_id = t.department_id
        WHERE t.id = m.team_id AND d.user_id = m.user_id AND d.disabled_date IS NOT NULL
    )
    AND NOT EXISTS (
        SELECT 1 FROM thunderdome.team t
        LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
        JOIN thunderdome.organization_user o
            ON o.organization_id = COALESCE(t.organization_id, od.organization_id)
        WHERE t.id = m.team_id AND o.user_id = m.user_id AND o.disabled_date IS NOT NULL
    );

-- A role someone was given on a project grants nothing while they are disabled in what owns it.
CREATE VIEW thunderdome.active_project_user AS
SELECT m.project_id, m.user_id, m.role, m.created_at, m.updated_at
FROM thunderdome.project_user m
WHERE NOT EXISTS (
    SELECT 1 FROM thunderdome.project p
    LEFT JOIN thunderdome.team t ON t.id = p.team_id
    LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
    WHERE p.id = m.project_id AND (
        EXISTS (SELECT 1 FROM thunderdome.team_user x
            WHERE x.team_id = p.team_id AND x.user_id = m.user_id AND x.disabled_date IS NOT NULL)
        OR EXISTS (SELECT 1 FROM thunderdome.department_user x
            WHERE x.department_id = od.id AND x.user_id = m.user_id AND x.disabled_date IS NOT NULL)
        OR EXISTS (SELECT 1 FROM thunderdome.organization_user x
            WHERE x.organization_id = COALESCE(p.organization_id, t.organization_id, od.organization_id)
                AND x.user_id = m.user_id AND x.disabled_date IS NOT NULL)
    )
);

-- +goose Down
DROP VIEW thunderdome.active_project_user;

CREATE OR REPLACE VIEW thunderdome.active_department_user AS
SELECT department_id, user_id, role, created_date, updated_date, title, notes
FROM thunderdome.department_user
WHERE disabled_date IS NULL;

CREATE OR REPLACE VIEW thunderdome.active_team_user AS
SELECT team_id, user_id, role, created_date, updated_date, title, notes
FROM thunderdome.team_user
WHERE disabled_date IS NULL;

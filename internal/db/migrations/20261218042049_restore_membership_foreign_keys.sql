-- +goose Up
-- The initial migration dropped these keys right after creating them, so deletes left rows behind (#1534).
-- What is removed here cannot be restored.

-- Teams of a department whose organization is gone may still be in use, so they are kept as teams of their own
-- rather than removed with the department.
UPDATE thunderdome.team t SET department_id = NULL
FROM thunderdome.organization_department d
WHERE t.department_id = d.id AND d.organization_id IS NOT NULL
    AND NOT EXISTS (SELECT 1 FROM thunderdome.organization o WHERE o.id = d.organization_id);

-- parents first, everything else belonging to these departments cascades
DELETE FROM thunderdome.organization_department d
WHERE d.organization_id IS NOT NULL
    AND NOT EXISTS (SELECT 1 FROM thunderdome.organization o WHERE o.id = d.organization_id);

DELETE FROM thunderdome.organization_user m
WHERE NOT EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = m.user_id)
    OR NOT EXISTS (SELECT 1 FROM thunderdome.organization o WHERE o.id = m.organization_id);

DELETE FROM thunderdome.department_user m
WHERE NOT EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = m.user_id)
    OR NOT EXISTS (SELECT 1 FROM thunderdome.organization_department d WHERE d.id = m.department_id);

DELETE FROM thunderdome.team_user m
WHERE NOT EXISTS (SELECT 1 FROM thunderdome.users u WHERE u.id = m.user_id)
    OR NOT EXISTS (SELECT 1 FROM thunderdome.team t WHERE t.id = m.team_id);

-- dropped first in case an instance has any of them already
ALTER TABLE thunderdome.organization_department
    DROP CONSTRAINT IF EXISTS organization_department_organization_id_fkey,
    ADD CONSTRAINT organization_department_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.organization_user
    DROP CONSTRAINT IF EXISTS organization_user_organization_id_fkey,
    ADD CONSTRAINT organization_user_organization_id_fkey
        FOREIGN KEY (organization_id) REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    DROP CONSTRAINT IF EXISTS organization_user_user_id_fkey,
    ADD CONSTRAINT organization_user_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES thunderdome.users(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.department_user
    DROP CONSTRAINT IF EXISTS department_user_department_id_fkey,
    ADD CONSTRAINT department_user_department_id_fkey
        FOREIGN KEY (department_id) REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    DROP CONSTRAINT IF EXISTS department_user_user_id_fkey,
    ADD CONSTRAINT department_user_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES thunderdome.users(id) ON DELETE CASCADE;

ALTER TABLE thunderdome.team_user
    DROP CONSTRAINT IF EXISTS team_user_team_id_fkey,
    ADD CONSTRAINT team_user_team_id_fkey
        FOREIGN KEY (team_id) REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    DROP CONSTRAINT IF EXISTS team_user_user_id_fkey,
    ADD CONSTRAINT team_user_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES thunderdome.users(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE thunderdome.team_user
    DROP CONSTRAINT IF EXISTS team_user_team_id_fkey,
    DROP CONSTRAINT IF EXISTS team_user_user_id_fkey;
ALTER TABLE thunderdome.department_user
    DROP CONSTRAINT IF EXISTS department_user_department_id_fkey,
    DROP CONSTRAINT IF EXISTS department_user_user_id_fkey;
ALTER TABLE thunderdome.organization_user
    DROP CONSTRAINT IF EXISTS organization_user_organization_id_fkey,
    DROP CONSTRAINT IF EXISTS organization_user_user_id_fkey;
ALTER TABLE thunderdome.organization_department
    DROP CONSTRAINT IF EXISTS organization_department_organization_id_fkey;

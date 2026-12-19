-- +goose Up
-- A disabled member keeps their membership but it grants nothing. Nothing disables anyone yet.
ALTER TABLE thunderdome.organization_user ADD COLUMN disabled_date TIMESTAMPTZ;
ALTER TABLE thunderdome.department_user ADD COLUMN disabled_date TIMESTAMPTZ;
ALTER TABLE thunderdome.team_user ADD COLUMN disabled_date TIMESTAMPTZ;

-- The one definition of an active member, which everything deciding access or audience reads in place of the tables.
CREATE VIEW thunderdome.active_organization_user AS
SELECT organization_id, user_id, role, created_date, updated_date, title, notes, external_id
FROM thunderdome.organization_user
WHERE disabled_date IS NULL;

CREATE VIEW thunderdome.active_department_user AS
SELECT department_id, user_id, role, created_date, updated_date, title, notes
FROM thunderdome.department_user
WHERE disabled_date IS NULL;

CREATE VIEW thunderdome.active_team_user AS
SELECT team_id, user_id, role, created_date, updated_date, title, notes
FROM thunderdome.team_user
WHERE disabled_date IS NULL;

-- +goose Down
DROP VIEW thunderdome.active_team_user;
DROP VIEW thunderdome.active_department_user;
DROP VIEW thunderdome.active_organization_user;
ALTER TABLE thunderdome.team_user DROP COLUMN disabled_date;
ALTER TABLE thunderdome.department_user DROP COLUMN disabled_date;
ALTER TABLE thunderdome.organization_user DROP COLUMN disabled_date;

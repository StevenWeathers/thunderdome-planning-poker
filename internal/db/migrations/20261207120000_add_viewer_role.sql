-- +goose Up
-- +goose StatementBegin
-- VIEWER is a read only role. Organization, department and team roles aren't constrained, project roles are.
ALTER TABLE thunderdome.project_user
    DROP CONSTRAINT project_user_role_check,
    ADD CONSTRAINT project_user_role_check CHECK (role IN ('ADMIN', 'MEMBER', 'VIEWER'));

ALTER TABLE thunderdome.project_user_invite
    DROP CONSTRAINT project_user_invite_role_check,
    ADD CONSTRAINT project_user_invite_role_check CHECK (role IN ('ADMIN', 'MEMBER', 'VIEWER'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Older versions treat any role other than ADMIN as a member, so viewers are removed rather than given write access
DELETE FROM thunderdome.project_user WHERE role = 'VIEWER';
DELETE FROM thunderdome.project_user_invite WHERE role = 'VIEWER';
DELETE FROM thunderdome.team_user WHERE role = 'VIEWER';
DELETE FROM thunderdome.team_user_invite WHERE role = 'VIEWER';
DELETE FROM thunderdome.department_user WHERE role = 'VIEWER';
DELETE FROM thunderdome.department_user_invite WHERE role = 'VIEWER';
DELETE FROM thunderdome.organization_user WHERE role = 'VIEWER';
DELETE FROM thunderdome.organization_user_invite WHERE role = 'VIEWER';

ALTER TABLE thunderdome.project_user
    DROP CONSTRAINT project_user_role_check,
    ADD CONSTRAINT project_user_role_check CHECK (role IN ('ADMIN', 'MEMBER'));

ALTER TABLE thunderdome.project_user_invite
    DROP CONSTRAINT project_user_invite_role_check,
    ADD CONSTRAINT project_user_invite_role_check CHECK (role IN ('ADMIN', 'MEMBER'));
-- +goose StatementEnd

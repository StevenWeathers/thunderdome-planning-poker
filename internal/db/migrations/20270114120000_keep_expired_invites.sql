-- +goose Up
-- +goose StatementBegin
-- Keep expired team, organization and department invites for a while, as project invites already are, so that
-- admins can still see and resend them instead of any new invite deleting them
CREATE OR REPLACE FUNCTION thunderdome.prune_team_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.team_user_invite WHERE expire_date < NOW() - INTERVAL '30 days';
    RETURN NULL;
END;
$$;
CREATE OR REPLACE FUNCTION thunderdome.prune_organization_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.organization_user_invite WHERE expire_date < NOW() - INTERVAL '30 days';
    RETURN NULL;
END;
$$;
CREATE OR REPLACE FUNCTION thunderdome.prune_department_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.department_user_invite WHERE expire_date < NOW() - INTERVAL '30 days';
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION thunderdome.prune_team_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.team_user_invite WHERE expire_date < NOW();
    RETURN NULL;
END;
$$;
CREATE OR REPLACE FUNCTION thunderdome.prune_organization_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.organization_user_invite WHERE expire_date < NOW();
    RETURN NULL;
END;
$$;
CREATE OR REPLACE FUNCTION thunderdome.prune_department_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.department_user_invite WHERE expire_date < NOW();
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Keep expired project invites for a while so that project admins can still see and resend them
CREATE OR REPLACE FUNCTION thunderdome.prune_project_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.project_user_invite WHERE expire_date < NOW() - INTERVAL '30 days';
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION thunderdome.prune_project_user_invites() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.project_user_invite WHERE expire_date < NOW();
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

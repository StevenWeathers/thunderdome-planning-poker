-- +goose Up
-- +goose StatementBegin
-- the secret in an emailed invite link: only its hash is kept, and it lives for 24 hours while the invite it opens
-- lives for 30 days and can be sent again
CREATE TABLE thunderdome.invite_code (
    code_hash BYTEA PRIMARY KEY,
    kind VARCHAR(16) NOT NULL CHECK (kind IN ('TEAM', 'ORGANIZATION', 'DEPARTMENT', 'PROJECT')),
    invite_id UUID NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expire_date TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours'
);
CREATE INDEX invite_code_invite_id_idx ON thunderdome.invite_code (invite_id);

CREATE OR REPLACE FUNCTION thunderdome.prune_invite_codes() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  DELETE FROM thunderdome.invite_code WHERE expire_date < NOW();
  RETURN NULL;
END;
$$;
CREATE TRIGGER prune_invite_codes AFTER INSERT ON thunderdome.invite_code
    FOR EACH STATEMENT EXECUTE FUNCTION thunderdome.prune_invite_codes();

ALTER TABLE thunderdome.team_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '30 days');
ALTER TABLE thunderdome.organization_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '30 days');
ALTER TABLE thunderdome.department_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '30 days');
ALTER TABLE thunderdome.project_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '30 days');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '24 hours');
ALTER TABLE thunderdome.department_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '24 hours');
ALTER TABLE thunderdome.organization_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '24 hours');
ALTER TABLE thunderdome.team_user_invite ALTER COLUMN expire_date SET DEFAULT (now() + INTERVAL '24 hours');
DROP TRIGGER IF EXISTS prune_invite_codes ON thunderdome.invite_code;
DROP FUNCTION IF EXISTS thunderdome.prune_invite_codes();
DROP TABLE IF EXISTS thunderdome.invite_code;
-- +goose StatementEnd

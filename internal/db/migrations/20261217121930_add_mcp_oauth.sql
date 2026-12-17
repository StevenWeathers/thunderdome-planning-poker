-- +goose Up
-- +goose StatementBegin

-- An app's request to connect to MCP with OAuth, from the authorization request until its code is exchanged
CREATE TABLE thunderdome.mcp_oauth_request (
    id uuid NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    client_id text NOT NULL,
    client_name text NOT NULL,
    redirect_uri text NOT NULL,
    state text NOT NULL DEFAULT '',
    code_challenge text NOT NULL,
    code_hash text UNIQUE,
    user_id uuid REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    sso_organization_id uuid REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    expire_date timestamp with time zone NOT NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX mcp_oauth_request_expire_idx ON thunderdome.mcp_oauth_request (expire_date);

-- A person's connection of an app
CREATE TABLE thunderdome.mcp_oauth_grant (
    id uuid NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    client_id text NOT NULL,
    client_name text NOT NULL,
    redirect_uri text NOT NULL,
    sso_organization_id uuid REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    last_used_date timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX mcp_oauth_grant_user_idx ON thunderdome.mcp_oauth_grant (user_id);
CREATE INDEX mcp_oauth_grant_sso_org_idx ON thunderdome.mcp_oauth_grant (sso_organization_id)
    WHERE sso_organization_id IS NOT NULL;

-- Only hashes of tokens are stored. A used refresh token is kept until it expires, to notice it being used again.
CREATE TABLE thunderdome.mcp_oauth_token (
    hash text NOT NULL PRIMARY KEY,
    grant_id uuid NOT NULL REFERENCES thunderdome.mcp_oauth_grant(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('access', 'refresh')),
    used_date timestamp with time zone,
    expire_date timestamp with time zone NOT NULL
);
CREATE INDEX mcp_oauth_token_grant_idx ON thunderdome.mcp_oauth_token (grant_id);
CREATE INDEX mcp_oauth_token_expire_idx ON thunderdome.mcp_oauth_token (expire_date);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.mcp_oauth_token;
DROP TABLE IF EXISTS thunderdome.mcp_oauth_grant;
DROP TABLE IF EXISTS thunderdome.mcp_oauth_request;

-- +goose StatementEnd

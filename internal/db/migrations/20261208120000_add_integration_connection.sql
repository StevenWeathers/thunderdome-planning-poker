-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.integration_connection (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    provider text NOT NULL,
    auth_type text NOT NULL DEFAULT 'token' CHECK (auth_type IN ('token', 'oauth')),
    name text NOT NULL,
    base_url text NOT NULL,
    api_url text NOT NULL,
    account text NOT NULL DEFAULT '',
    secret text NOT NULL,
    -- 1 is a bare token encrypted as jira_instance did, 2 is a JSON secret with an HKDF derived key
    secret_version smallint NOT NULL,
    status text NOT NULL DEFAULT 'ok' CHECK (status IN ('ok', 'reconnect')),
    last_used_at timestamp with time zone,
    last_used_for text NOT NULL DEFAULT '',
    last_error text NOT NULL DEFAULT '',
    expires_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
CREATE INDEX integration_connection_user_id_idx ON thunderdome.integration_connection (user_id);

-- ids are kept, so that the jira-instances API goes on working with them
INSERT INTO thunderdome.integration_connection
    (id, user_id, provider, name, base_url, api_url, account, secret, secret_version, created_at, updated_at)
SELECT id, user_id, CASE WHEN jira_data_center THEN 'jira_data_center' ELSE 'jira_cloud' END,
    host, host, host, client_mail, access_token, 1, created_date, updated_date
FROM thunderdome.jira_instance;

DROP TABLE thunderdome.jira_instance;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE TABLE thunderdome.jira_instance (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    host text NOT NULL,
    client_mail text NOT NULL,
    access_token text NOT NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    updated_date timestamp with time zone NOT NULL DEFAULT now(),
    jira_data_center boolean NOT NULL DEFAULT false
);

-- connections to other tools are lost, and older versions can't read version 2 secrets, so tokens saved since the
-- upgrade have to be entered again
INSERT INTO thunderdome.jira_instance
    (id, user_id, host, client_mail, access_token, created_date, updated_date, jira_data_center)
SELECT id, user_id, base_url, account, secret, created_at, updated_at, provider = 'jira_data_center'
FROM thunderdome.integration_connection
WHERE provider IN ('jira_cloud', 'jira_data_center') AND auth_type = 'token';

DROP TABLE thunderdome.integration_connection;
-- +goose StatementEnd

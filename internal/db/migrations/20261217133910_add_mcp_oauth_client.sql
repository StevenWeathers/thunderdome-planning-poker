-- +goose Up
-- +goose StatementBegin

-- An app that registered itself with Dynamic Client Registration. Apps with a Client ID Metadata Document aren't stored.
CREATE TABLE thunderdome.mcp_oauth_client (
    id text NOT NULL PRIMARY KEY,
    name text NOT NULL,
    redirect_uris jsonb NOT NULL,
    created_date timestamp with time zone NOT NULL DEFAULT now(),
    -- when someone last connected it or it renewed its tokens, NULL until first connected
    used_date timestamp with time zone
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.mcp_oauth_client;

-- +goose StatementEnd

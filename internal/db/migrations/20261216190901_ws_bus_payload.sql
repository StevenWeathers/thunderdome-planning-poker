-- +goose Up
-- +goose StatementBegin
-- websocket events too big for a NOTIFY, kept for the other nodes to read and purged by the bus a minute later.
-- UNLOGGED as nothing in it outlives the moment it is read.
CREATE UNLOGGED TABLE thunderdome.ws_bus_payload (
    id         UUID PRIMARY KEY,
    data       BYTEA       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ws_bus_payload_created_idx ON thunderdome.ws_bus_payload (created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.ws_bus_payload;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- claims on what people are changing in a live room, shared by every node when the websocket bus connects several.
-- UNLOGGED as a claim lasts seconds, so losing the table in a crash costs nothing.
CREATE UNLOGGED TABLE thunderdome.ws_claim (
    namespace  TEXT        NOT NULL,
    room_id    TEXT        NOT NULL,
    claim_key  TEXT        NOT NULL,
    user_id    TEXT        NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (namespace, room_id, claim_key)
);
CREATE INDEX ws_claim_user_idx ON thunderdome.ws_claim (namespace, room_id, user_id);
CREATE INDEX ws_claim_expires_idx ON thunderdome.ws_claim (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.ws_claim;
-- +goose StatementEnd

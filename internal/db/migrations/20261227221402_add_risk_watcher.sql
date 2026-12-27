-- +goose Up
-- who has asked to be told of changes to a risk
CREATE TABLE thunderdome.risk_watcher (
    risk_id uuid NOT NULL REFERENCES thunderdome.risk(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_date timestamptz NOT NULL DEFAULT NOW(),
    PRIMARY KEY (risk_id, user_id)
);
CREATE INDEX risk_watcher_user_idx ON thunderdome.risk_watcher (user_id);

-- +goose Down
DROP TABLE thunderdome.risk_watcher;

-- +goose Up
-- +goose StatementBegin
-- the changes of the wiki pages being written live, shared by every node when the websocket bus connects several.
-- UNLOGGED as they are only kept while people are writing, and those reconnect and send their documents again.
CREATE UNLOGGED TABLE thunderdome.wiki_live_room (
    page_id    TEXT PRIMARY KEY,
    epoch      TEXT        NOT NULL,
    version    INTEGER     NOT NULL,
    first_n    INTEGER     NOT NULL DEFAULT 0,
    next_n     INTEGER     NOT NULL DEFAULT 0,
    bytes      INTEGER     NOT NULL DEFAULT 0,
    resumed    BOOLEAN     NOT NULL DEFAULT FALSE,
    keep_until TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNLOGGED TABLE thunderdome.wiki_live_update (
    page_id TEXT    NOT NULL REFERENCES thunderdome.wiki_live_room (page_id) ON DELETE CASCADE,
    n       INTEGER NOT NULL,
    change  TEXT    NOT NULL,
    PRIMARY KEY (page_id, n)
);

-- how many writers each node has on a page, with when the node last said it was alive so a crash frees the page
CREATE UNLOGGED TABLE thunderdome.wiki_live_member (
    page_id TEXT        NOT NULL REFERENCES thunderdome.wiki_live_room (page_id) ON DELETE CASCADE,
    node_id TEXT        NOT NULL,
    members INTEGER     NOT NULL,
    beat_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (page_id, node_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.wiki_live_member;
DROP TABLE thunderdome.wiki_live_update;
DROP TABLE thunderdome.wiki_live_room;
-- +goose StatementEnd

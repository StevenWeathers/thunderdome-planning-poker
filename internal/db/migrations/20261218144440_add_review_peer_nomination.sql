-- +goose Up
-- +goose StatementBegin

-- how many peers each person names, and the most peer reviews anyone writes
ALTER TABLE thunderdome.review_cycle
    ADD COLUMN peer_count INTEGER NOT NULL DEFAULT 3 CHECK (peer_count > 0),
    ADD COLUMN peer_cap INTEGER NOT NULL DEFAULT 5 CHECK (peer_cap > 0);

-- a peer someone has named who their reporting lead has yet to approve. Approval makes it a review_pairing.
CREATE TABLE thunderdome.review_peer_nomination (
    cycle_id UUID NOT NULL REFERENCES thunderdome.review_cycle(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    peer_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (cycle_id, subject_id, peer_id),
    CHECK (subject_id <> peer_id)
);
CREATE INDEX review_peer_nomination_peer_idx ON thunderdome.review_peer_nomination(peer_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.review_peer_nomination;
ALTER TABLE thunderdome.review_cycle DROP COLUMN peer_count, DROP COLUMN peer_cap;

-- +goose StatementEnd

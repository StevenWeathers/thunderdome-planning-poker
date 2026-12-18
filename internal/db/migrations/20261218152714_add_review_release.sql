-- +goose Up
-- +goose StatementBegin

-- results can be shared once the cycle owner has opened release
ALTER TABLE thunderdome.review_cycle ADD COLUMN released_date TIMESTAMPTZ;

-- the peer and upward answers as they stood at release, which are all that is combined without names. Reopening a
-- review afterwards changes nothing anyone has seen.
ALTER TABLE thunderdome.review_pairing ADD COLUMN released_answers JSONB;

-- a reopened review was submitted before, so it stays a record, and counts as it did where progress is not told
ALTER TABLE thunderdome.review_pairing ADD COLUMN reopened_date TIMESTAMPTZ;

-- whose results their reporting lead has shared with them, and what they said on reading them
CREATE TABLE thunderdome.review_share (
    cycle_id UUID NOT NULL REFERENCES thunderdome.review_cycle(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    shared_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    shared_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_date TIMESTAMPTZ,
    response TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (cycle_id, subject_id)
);

-- every time an HR reviewer reads someone's results
CREATE TABLE thunderdome.review_read_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cycle_id UUID NOT NULL REFERENCES thunderdome.review_cycle(id) ON DELETE CASCADE,
    subject_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reader_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    read_date TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX review_read_log_cycle_idx ON thunderdome.review_read_log(cycle_id, subject_id);

-- an organization admin lets a lead linked since read the earlier reviews too
ALTER TABLE thunderdome.organization_reporting_link ADD COLUMN review_history BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE thunderdome.organization_reporting_link DROP COLUMN review_history;
DROP TABLE IF EXISTS thunderdome.review_read_log;
DROP TABLE IF EXISTS thunderdome.review_share;
ALTER TABLE thunderdome.review_pairing DROP COLUMN reopened_date;
ALTER TABLE thunderdome.review_pairing DROP COLUMN released_answers;
ALTER TABLE thunderdome.review_cycle DROP COLUMN released_date;

-- +goose StatementEnd

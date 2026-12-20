-- +goose Up
-- +goose StatementBegin
-- what a person did with an occurrence of a ceremony, so it is asked about once and never logged twice
CREATE TABLE thunderdome.project_ceremony_response (
    ceremony_id UUID NOT NULL REFERENCES thunderdome.project_ceremony(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- the day in the ceremony's own time zone
    occurrence_date DATE NOT NULL,
    status VARCHAR(10) NOT NULL CHECK (status IN ('CONFIRMED', 'SKIPPED')),
    -- the time logged, empty once that entry is deleted
    entry_id UUID REFERENCES thunderdome.project_time_entry(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (ceremony_id, user_id, occurrence_date)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_ceremony_response;
-- +goose StatementEnd

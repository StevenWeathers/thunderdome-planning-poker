-- +goose Up
-- +goose StatementBegin
-- a day a ceremony is not held on, such as a holiday, without ending the series
CREATE TABLE thunderdome.project_ceremony_cancellation (
    ceremony_id UUID NOT NULL REFERENCES thunderdome.project_ceremony(id) ON DELETE CASCADE,
    -- the day in the ceremony's own time zone
    occurrence_date DATE NOT NULL,
    cancelled_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (ceremony_id, occurrence_date)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_ceremony_cancellation;
-- +goose StatementEnd

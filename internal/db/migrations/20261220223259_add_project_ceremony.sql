-- +goose Up
-- +goose StatementBegin
-- a meeting a project holds again and again, such as a standup, whose time members confirm once it has happened
CREATE TABLE thunderdome.project_ceremony (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    category_id UUID NOT NULL,
    title VARCHAR(100) NOT NULL,
    duration_minutes INTEGER NOT NULL CHECK (duration_minutes BETWEEN 1 AND 1440),
    -- the time of day it starts, in the zone below
    start_time TIME NOT NULL,
    time_zone VARCHAR(64) NOT NULL,
    -- the days of the week it is held on, one bit each from Sunday (1) to Saturday (64)
    weekdays SMALLINT NOT NULL CHECK (weekdays BETWEEN 1 AND 127),
    -- it is held every this many weeks, counted from the Monday of the week of the first day
    interval_weeks SMALLINT NOT NULL DEFAULT 1 CHECK (interval_weeks BETWEEN 1 AND 52),
    start_date DATE NOT NULL,
    end_date DATE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    -- everyone with access to the project is asked, or only those named in project_ceremony_attendee
    all_members BOOLEAN NOT NULL DEFAULT TRUE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (end_date IS NULL OR end_date >= start_date),
    UNIQUE (project_id, id),
    FOREIGN KEY (project_id, category_id) REFERENCES thunderdome.project_time_category (project_id, id)
);
CREATE INDEX idx_project_ceremony_project ON thunderdome.project_ceremony (project_id);

CREATE TABLE thunderdome.project_ceremony_attendee (
    ceremony_id UUID NOT NULL REFERENCES thunderdome.project_ceremony(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    PRIMARY KEY (ceremony_id, user_id)
);

ALTER TABLE thunderdome.project_time_entry
    ADD CONSTRAINT project_time_entry_ceremony_fkey
    FOREIGN KEY (ceremony_id) REFERENCES thunderdome.project_ceremony(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_time_entry DROP CONSTRAINT project_time_entry_ceremony_fkey;
DROP TABLE thunderdome.project_ceremony_attendee;
DROP TABLE thunderdome.project_ceremony;
-- +goose StatementEnd

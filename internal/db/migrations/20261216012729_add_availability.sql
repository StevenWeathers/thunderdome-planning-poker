-- +goose Up
-- +goose StatementBegin
-- when a person works and how much of that time goes to planned work, shared by every sprint they are in
CREATE TABLE thunderdome.user_availability (
    user_id UUID PRIMARY KEY REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    -- the weekdays worked, as a bitmask with bit 0 for Sunday to bit 6 for Saturday
    working_days SMALLINT NOT NULL DEFAULT 62 CHECK (working_days BETWEEN 1 AND 127),
    focus_percent SMALLINT NOT NULL DEFAULT 100 CHECK (focus_percent BETWEEN 1 AND 100),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- days a person is away, kept as dates only
CREATE TABLE thunderdome.user_time_off (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (end_date >= start_date)
);

CREATE INDEX idx_user_time_off_user_dates ON thunderdome.user_time_off(user_id, start_date, end_date);

-- days off for everyone in a team, department or organization
CREATE TABLE thunderdome.calendar_holiday (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    department_id UUID REFERENCES thunderdome.organization_department(id) ON DELETE CASCADE,
    team_id UUID REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    holiday_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CHECK (num_nonnulls(organization_id, department_id, team_id) = 1)
);

CREATE INDEX idx_calendar_holiday_organization ON thunderdome.calendar_holiday(organization_id, holiday_date) WHERE organization_id IS NOT NULL;
CREATE INDEX idx_calendar_holiday_department ON thunderdome.calendar_holiday(department_id, holiday_date) WHERE department_id IS NOT NULL;
CREATE INDEX idx_calendar_holiday_team ON thunderdome.calendar_holiday(team_id, holiday_date) WHERE team_id IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.calendar_holiday;
DROP TABLE thunderdome.user_time_off;
DROP TABLE thunderdome.user_availability;
-- +goose StatementEnd

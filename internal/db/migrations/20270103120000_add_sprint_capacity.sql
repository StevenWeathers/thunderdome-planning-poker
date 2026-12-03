-- +goose Up
-- +goose StatementBegin
-- what each person has to give a sprint when fully available, before time off and allocation are taken from it
CREATE TABLE thunderdome.project_sprint_capacity (
    sprint_id UUID NOT NULL REFERENCES thunderdome.project_sprint(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    points NUMERIC(8, 2) NOT NULL DEFAULT 0 CHECK (points >= 0),
    hours NUMERIC(8, 2) NOT NULL DEFAULT 0 CHECK (hours >= 0),
    days_off NUMERIC(5, 1) NOT NULL DEFAULT 0 CHECK (days_off >= 0),
    allocation_percent INTEGER NOT NULL DEFAULT 100 CHECK (allocation_percent BETWEEN 0 AND 100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (sprint_id, user_id)
);

CREATE INDEX idx_project_sprint_capacity_user_id ON thunderdome.project_sprint_capacity(user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_sprint_capacity;
-- +goose StatementEnd

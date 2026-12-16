-- +goose Up
-- +goose StatementBegin
-- how many posts and votes the checks against bots turned away, per project, day and reason. Never what was sent.
CREATE TABLE thunderdome.feedback_blocked (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    day DATE NOT NULL DEFAULT CURRENT_DATE,
    reason VARCHAR(40) NOT NULL,
    total INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (project_id, day, reason)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.feedback_blocked;
-- +goose StatementEnd

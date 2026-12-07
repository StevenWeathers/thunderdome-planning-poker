-- +goose Up
-- +goose StatementBegin
-- minutes for each timed phase, e.g. {"brainstorm": 10, "group": 5, "vote": 3, "action": 10}.
-- a missing phase or 0 means it is untimed
ALTER TABLE thunderdome.retro
    ADD COLUMN phase_time_limits JSONB NOT NULL DEFAULT '{}';

ALTER TABLE thunderdome.retro_settings
    ADD COLUMN phase_time_limits JSONB NOT NULL DEFAULT '{}';

UPDATE thunderdome.retro
SET phase_time_limits = jsonb_build_object('brainstorm', phase_time_limit_min)
WHERE phase_time_limit_min > 0;

UPDATE thunderdome.retro_settings
SET phase_time_limits = jsonb_build_object('brainstorm', phase_time_limit_min)
WHERE COALESCE(phase_time_limit_min, 0) > 0;

ALTER TABLE thunderdome.retro DROP COLUMN phase_time_limit_min;
ALTER TABLE thunderdome.retro_settings DROP COLUMN phase_time_limit_min;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.retro ADD COLUMN phase_time_limit_min SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE thunderdome.retro_settings ADD COLUMN phase_time_limit_min INT2 DEFAULT 0;

UPDATE thunderdome.retro
SET phase_time_limit_min = COALESCE((phase_time_limits->>'brainstorm')::smallint, 0);

UPDATE thunderdome.retro_settings
SET phase_time_limit_min = COALESCE((phase_time_limits->>'brainstorm')::smallint, 0);

ALTER TABLE thunderdome.retro_settings
    DROP COLUMN phase_time_limits;

ALTER TABLE thunderdome.retro
    DROP COLUMN phase_time_limits;
-- +goose StatementEnd

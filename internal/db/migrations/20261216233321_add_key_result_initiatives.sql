-- +goose Up
-- +goose StatementBegin

-- a key result may also be measured by the work of the initiatives it counts
ALTER TABLE thunderdome.objective_key_result ALTER COLUMN source TYPE VARCHAR(20);
ALTER TABLE thunderdome.objective_key_result DROP CONSTRAINT check_objective_key_result_source;
ALTER TABLE thunderdome.objective_key_result ADD CONSTRAINT check_objective_key_result_source
    CHECK (source IN ('manual', 'items', 'epics', 'releases', 'initiatives'));

CREATE TABLE thunderdome.objective_key_result_initiative (
    key_result_id UUID NOT NULL REFERENCES thunderdome.objective_key_result(id) ON DELETE CASCADE,
    initiative_id UUID NOT NULL REFERENCES thunderdome.initiative(id) ON DELETE CASCADE,
    created_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (key_result_id, initiative_id)
);

CREATE INDEX objective_key_result_initiative_initiative_idx
    ON thunderdome.objective_key_result_initiative (initiative_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.objective_key_result_initiative;
DELETE FROM thunderdome.objective_key_result WHERE source = 'initiatives';
ALTER TABLE thunderdome.objective_key_result DROP CONSTRAINT check_objective_key_result_source;
ALTER TABLE thunderdome.objective_key_result ADD CONSTRAINT check_objective_key_result_source
    CHECK (source IN ('manual', 'items', 'epics', 'releases'));
ALTER TABLE thunderdome.objective_key_result ALTER COLUMN source TYPE VARCHAR(10);

-- +goose StatementEnd

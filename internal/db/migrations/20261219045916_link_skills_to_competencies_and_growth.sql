-- +goose Up
CREATE TABLE thunderdome.competency_skill (
    competency_id UUID NOT NULL REFERENCES thunderdome.competency (id) ON DELETE CASCADE,
    skill_id UUID NOT NULL REFERENCES thunderdome.organization_skill (id) ON DELETE CASCADE,
    -- the member skill level expected, 0 when none is given
    level SMALLINT NOT NULL DEFAULT 0 CHECK (level BETWEEN 0 AND 4),
    PRIMARY KEY (competency_id, skill_id)
);
CREATE INDEX competency_skill_skill_idx ON thunderdome.competency_skill (skill_id);

ALTER TABLE thunderdome.growth_action
    ADD COLUMN skill_id UUID REFERENCES thunderdome.organization_skill (id) ON DELETE SET NULL;
CREATE INDEX growth_action_skill_idx ON thunderdome.growth_action (skill_id);

-- +goose Down
ALTER TABLE thunderdome.growth_action DROP COLUMN skill_id;
DROP TABLE thunderdome.competency_skill;

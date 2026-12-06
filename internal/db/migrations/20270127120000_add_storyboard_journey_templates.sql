-- +goose Up
-- +goose StatementBegin

-- journey rows are shown above the stories of a storyboard when turned on, and a story form can start from the
-- "As a, I want, so that" template
ALTER TABLE thunderdome.storyboard ADD COLUMN IF NOT EXISTS journey_enabled boolean DEFAULT false NOT NULL;
ALTER TABLE thunderdome.storyboard ADD COLUMN IF NOT EXISTS story_template boolean DEFAULT false NOT NULL;

-- what the facilitators write about each column of a journey: its activity, step, emotion, pain point and opportunity
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_journey_cell (
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    column_id uuid NOT NULL REFERENCES thunderdome.storyboard_column(id) ON DELETE CASCADE,
    row_kind text NOT NULL CHECK (row_kind IN ('activity', 'step', 'emotion', 'pain_point', 'opportunity')),
    text text DEFAULT '' NOT NULL,
    emotion smallint CHECK (emotion BETWEEN 1 AND 5),
    persona_id uuid REFERENCES thunderdome.storyboard_persona(id) ON DELETE SET NULL,
    updated_date timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    PRIMARY KEY (column_id, row_kind)
);

CREATE INDEX IF NOT EXISTS storyboard_journey_cell_storyboard_idx
    ON thunderdome.storyboard_journey_cell (storyboard_id);

-- storyboards to start from: the structure of a board without its stories, kept for the scope that saved it
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_template (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    name varchar(256) NOT NULL,
    description text DEFAULT '' NOT NULL,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_public boolean DEFAULT false NOT NULL,
    created_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    organization_id uuid REFERENCES thunderdome.organization(id) ON DELETE CASCADE,
    team_id uuid REFERENCES thunderdome.team(id) ON DELETE CASCADE,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_template_scope_idx
    ON thunderdome.storyboard_template (organization_id, team_id);

ALTER TABLE thunderdome.storyboard_template ADD CONSTRAINT storyboard_template_scope_check CHECK (
    (is_public = true AND num_nonnulls(organization_id, team_id) = 0)
    OR (is_public = false AND num_nonnulls(organization_id, team_id) = 1)
);

-- the built in templates everyone can start from
INSERT INTO thunderdome.storyboard_template (name, description, data, is_public) VALUES
('Story map', 'User activities across the top with their stories below, and a goal for later ideas.',
 '{"journeyEnabled": false, "colorLegend": [], "personas": [], "goals": [
   {"name": "User activities", "defaultStoryColor": null, "columns": [
     {"name": "Discover", "defaultStoryColor": null},
     {"name": "Get started", "defaultStoryColor": null},
     {"name": "Use", "defaultStoryColor": null},
     {"name": "Maintain", "defaultStoryColor": null}]},
   {"name": "Later ideas", "defaultStoryColor": null, "columns": [
     {"name": "Backlog", "defaultStoryColor": null}]}]}'::jsonb, true),
('User journey', 'The stages a customer goes through, with journey rows for their activities, emotions and pain points.',
 '{"journeyEnabled": true, "colorLegend": [], "personas": [
   {"name": "Customer", "role": "Customer", "description": ""}], "goals": [
   {"name": "Customer journey", "defaultStoryColor": null, "columns": [
     {"name": "Awareness", "defaultStoryColor": null},
     {"name": "Consideration", "defaultStoryColor": null},
     {"name": "Purchase", "defaultStoryColor": null},
     {"name": "Onboarding", "defaultStoryColor": null},
     {"name": "Retention", "defaultStoryColor": null}]}]}'::jsonb, true),
('Impact map', 'Why, who, how and what: a goal with the actors, the impacts on them and the deliverables.',
 '{"journeyEnabled": false, "colorLegend": [], "personas": [], "goals": [
   {"name": "Impact map", "defaultStoryColor": null, "columns": [
     {"name": "Goal", "defaultStoryColor": null},
     {"name": "Actors", "defaultStoryColor": null},
     {"name": "Impacts", "defaultStoryColor": null},
     {"name": "Deliverables", "defaultStoryColor": null}]}]}'::jsonb, true);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS thunderdome.storyboard_template;
DROP TABLE IF EXISTS thunderdome.storyboard_journey_cell;
ALTER TABLE thunderdome.storyboard DROP COLUMN IF EXISTS story_template;
ALTER TABLE thunderdome.storyboard DROP COLUMN IF EXISTS journey_enabled;

-- +goose StatementEnd

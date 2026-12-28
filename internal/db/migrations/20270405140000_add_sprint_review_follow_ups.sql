-- +goose Up
-- +goose StatementBegin
-- issues and work items can be made from Sprint Review feedback, as they are from retro action items
ALTER TABLE thunderdome.external_link
    ADD COLUMN sprint_review_feedback_id uuid REFERENCES thunderdome.sprint_review_feedback(id) ON DELETE CASCADE,
    DROP CONSTRAINT external_link_check,
    ADD CONSTRAINT external_link_check CHECK (num_nonnulls(
        poker_story_id, retro_action_id, storyboard_story_id, project_item_id, sprint_review_feedback_id) = 1);
CREATE INDEX external_link_sprint_review_feedback_idx ON thunderdome.external_link (sprint_review_feedback_id);

ALTER TABLE thunderdome.session_work_item
    ADD COLUMN sprint_review_feedback_id uuid UNIQUE
        REFERENCES thunderdome.sprint_review_feedback(id) ON DELETE CASCADE,
    DROP CONSTRAINT session_work_item_one_record,
    ADD CONSTRAINT session_work_item_one_record CHECK (
        num_nonnulls(retro_action_id, storyboard_story_id, sprint_review_feedback_id) = 1);

-- an action item made in a Sprint Review is one of the team's action items, without a retro
ALTER TABLE thunderdome.retro_action
    ADD COLUMN sprint_review_id uuid REFERENCES thunderdome.sprint_review(id) ON DELETE CASCADE,
    ADD COLUMN sprint_review_feedback_id uuid
        REFERENCES thunderdome.sprint_review_feedback(id) ON DELETE SET NULL;
CREATE INDEX retro_action_sprint_review_id_idx ON thunderdome.retro_action (sprint_review_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.retro_action WHERE sprint_review_id IS NOT NULL;
ALTER TABLE thunderdome.retro_action DROP COLUMN sprint_review_feedback_id, DROP COLUMN sprint_review_id;

DELETE FROM thunderdome.session_work_item WHERE sprint_review_feedback_id IS NOT NULL;
ALTER TABLE thunderdome.session_work_item
    DROP CONSTRAINT session_work_item_one_record,
    DROP COLUMN sprint_review_feedback_id,
    ADD CONSTRAINT session_work_item_one_record CHECK ((retro_action_id IS NULL) <> (storyboard_story_id IS NULL));

DELETE FROM thunderdome.external_link WHERE sprint_review_feedback_id IS NOT NULL;
ALTER TABLE thunderdome.external_link
    DROP CONSTRAINT external_link_check,
    DROP COLUMN sprint_review_feedback_id,
    ADD CONSTRAINT external_link_check CHECK (
        num_nonnulls(poker_story_id, retro_action_id, storyboard_story_id, project_item_id) = 1);
-- +goose StatementEnd

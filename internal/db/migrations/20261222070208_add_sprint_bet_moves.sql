-- +goose Up
-- +goose StatementBegin
-- where completing a sprint moved its unfinished bets and their work, so reopening it can put them back
CREATE TABLE thunderdome.project_sprint_bet_move (
    sprint_id uuid NOT NULL REFERENCES thunderdome.project_sprint(id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES thunderdome.project_item(id) ON DELETE CASCADE,
    -- the sprint it left, none when it was in none
    from_sprint_id uuid REFERENCES thunderdome.project_sprint(id) ON DELETE CASCADE,
    to_sprint_id uuid REFERENCES thunderdome.project_sprint(id) ON DELETE SET NULL,
    -- the stored state of a pitch before it was returned to shaping
    previous_state text,
    PRIMARY KEY (sprint_id, item_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.project_sprint_bet_move;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- a game linked to two projects is answered in each of them on its own
ALTER TABLE thunderdome.project_time_suggestion_answer DROP CONSTRAINT project_time_suggestion_answer_pkey;
ALTER TABLE thunderdome.project_time_suggestion_answer
    ADD PRIMARY KEY (project_id, source_type, source_id, user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_time_suggestion_answer DROP CONSTRAINT project_time_suggestion_answer_pkey;
ALTER TABLE thunderdome.project_time_suggestion_answer ADD PRIMARY KEY (source_type, source_id, user_id);
-- +goose StatementEnd

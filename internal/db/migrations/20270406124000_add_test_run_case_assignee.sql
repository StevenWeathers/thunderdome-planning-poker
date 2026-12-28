-- +goose Up
-- who is to run a case of a test run
ALTER TABLE thunderdome.test_run_case
    ADD COLUMN assignee_id uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL;
CREATE INDEX test_run_case_assignee_id_idx ON thunderdome.test_run_case (assignee_id);

-- +goose Down
ALTER TABLE thunderdome.test_run_case DROP COLUMN assignee_id;

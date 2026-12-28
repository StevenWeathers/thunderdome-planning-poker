-- +goose Up
-- the bugs raised from, or found again by, a failed test result
CREATE TABLE thunderdome.test_result_bug (
    result_id uuid NOT NULL REFERENCES thunderdome.test_result (id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES thunderdome.project_item (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (result_id, item_id)
);
CREATE INDEX test_result_bug_item_id_idx ON thunderdome.test_result_bug (item_id);

-- +goose Down
DROP TABLE thunderdome.test_result_bug;

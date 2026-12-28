-- +goose Up
-- the work items of its project a test case checks
CREATE TABLE thunderdome.test_case_item (
    case_id uuid NOT NULL REFERENCES thunderdome.test_case (id) ON DELETE CASCADE,
    item_id uuid NOT NULL REFERENCES thunderdome.project_item (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (case_id, item_id)
);
CREATE INDEX test_case_item_item_id_idx ON thunderdome.test_case_item (item_id);

-- +goose Down
DROP TABLE thunderdome.test_case_item;

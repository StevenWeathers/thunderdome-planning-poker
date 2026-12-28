-- +goose Up
-- files attached to a test case. As with work item attachments their bytes are kept in a directory or a bucket, which
-- is where storage_key says, and are removed by the sweep once no row points to them.
CREATE TABLE thunderdome.test_case_attachment (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES thunderdome.project (id) ON DELETE CASCADE,
    case_id uuid NOT NULL REFERENCES thunderdome.test_case (id) ON DELETE CASCADE,
    created_by uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    name text NOT NULL,
    content_type text NOT NULL,
    size bigint NOT NULL,
    storage text NOT NULL CHECK (storage <> 'database'),
    storage_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX test_case_attachment_case_id_idx ON thunderdome.test_case_attachment (case_id, created_at);
CREATE INDEX test_case_attachment_project_id_idx ON thunderdome.test_case_attachment (project_id);
CREATE INDEX test_case_attachment_created_by_idx ON thunderdome.test_case_attachment (created_by);
CREATE INDEX test_case_attachment_storage_key_idx ON thunderdome.test_case_attachment (storage, storage_key);

-- +goose Down
DROP TABLE thunderdome.test_case_attachment;

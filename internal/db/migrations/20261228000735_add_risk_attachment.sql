-- +goose Up
-- files attached to a risk. As with work item attachments their bytes are kept in a directory or a bucket, which is
-- where storage_key says, and are removed by the sweep once no row points to them.
CREATE TABLE thunderdome.risk_attachment (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    risk_id uuid NOT NULL REFERENCES thunderdome.risk (id) ON DELETE CASCADE,
    created_by uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    name text NOT NULL,
    content_type text NOT NULL,
    size bigint NOT NULL,
    storage text NOT NULL CHECK (storage <> 'database'),
    storage_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX risk_attachment_risk_id_idx ON thunderdome.risk_attachment (risk_id, created_at);
CREATE INDEX risk_attachment_storage_key_idx ON thunderdome.risk_attachment (storage, storage_key);

-- +goose Down
DROP TABLE thunderdome.risk_attachment;

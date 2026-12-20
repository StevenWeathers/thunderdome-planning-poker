-- +goose Up
ALTER TABLE thunderdome.support_ticket_message ADD COLUMN is_resolution BOOLEAN NOT NULL DEFAULT FALSE;
-- the current resolution, none once the ticket is reopened while the message stays in the thread
ALTER TABLE thunderdome.support_ticket ADD COLUMN resolution_message_id UUID
    REFERENCES thunderdome.support_ticket_message(id) ON DELETE SET NULL;
CREATE INDEX idx_support_ticket_resolution_message ON thunderdome.support_ticket(resolution_message_id);

-- +goose Down
ALTER TABLE thunderdome.support_ticket DROP COLUMN resolution_message_id;
ALTER TABLE thunderdome.support_ticket_message DROP COLUMN is_resolution;

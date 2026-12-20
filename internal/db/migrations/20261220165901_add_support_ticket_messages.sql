-- +goose Up
CREATE TABLE thunderdome.support_ticket_message (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    ticket_id UUID NOT NULL REFERENCES thunderdome.support_ticket(id) ON DELETE CASCADE,
    user_id UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    -- which side wrote it, as the author may be an admin writing on their own ticket or since deleted
    from_admin BOOLEAN NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_support_ticket_message_ticket ON thunderdome.support_ticket_message(ticket_id, created_at);
CREATE INDEX idx_support_ticket_message_user ON thunderdome.support_ticket_message(user_id);

-- +goose Down
DROP TABLE thunderdome.support_ticket_message;

-- +goose Up
-- +goose StatementBegin
-- what people say about a diagram, kept apart from its drawing so that it is never exported or published
CREATE TABLE thunderdome.diagram_comment (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    diagram_id UUID NOT NULL REFERENCES thunderdome.diagram(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES thunderdome.diagram_comment(id) ON DELETE CASCADE,
    comment TEXT NOT NULL,
    -- the shape or connector a thread is about, empty for the diagram, with what it was when commented on
    target_id VARCHAR(40) NOT NULL DEFAULT '',
    target_type VARCHAR(40) NOT NULL DEFAULT '',
    target_text TEXT NOT NULL DEFAULT '',
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX diagram_comment_diagram_idx ON thunderdome.diagram_comment (diagram_id, created_date);
CREATE INDEX diagram_comment_parent_idx ON thunderdome.diagram_comment (parent_id);

CREATE TABLE thunderdome.diagram_comment_reaction (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    comment_id UUID NOT NULL REFERENCES thunderdome.diagram_comment(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    reaction TEXT NOT NULL,
    created_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, comment_id, reaction)
);

CREATE INDEX diagram_comment_reaction_comment_idx ON thunderdome.diagram_comment_reaction (comment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.diagram_comment_reaction;
DROP TABLE thunderdome.diagram_comment;
-- +goose StatementEnd

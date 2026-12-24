-- +goose Up
-- +goose StatementBegin
-- who was asked to approve a published version of a diagram, and what they decided. A version never changes, so a
-- decision stands for as long as the version does.
CREATE TABLE thunderdome.diagram_version_approver (
    diagram_id UUID NOT NULL,
    version INTEGER NOT NULL,
    user_id UUID NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    requested_by UUID REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    decision TEXT NOT NULL DEFAULT ''
        CONSTRAINT diagram_version_approver_decision_check CHECK (decision IN ('', 'approved', 'changes_requested')),
    note TEXT NOT NULL DEFAULT '',
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (diagram_id, version, user_id),
    FOREIGN KEY (diagram_id, version) REFERENCES thunderdome.diagram_version(diagram_id, version) ON DELETE CASCADE
);

CREATE INDEX idx_diagram_version_approver_user_id ON thunderdome.diagram_version_approver(user_id);

-- how many of those asked must approve a version, 0 for all of them
ALTER TABLE thunderdome.diagram_version
    ADD COLUMN approval_min INTEGER NOT NULL DEFAULT 0
        CONSTRAINT diagram_version_approval_min_check CHECK (approval_min BETWEEN 0 AND 20);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.diagram_version DROP COLUMN approval_min;
DROP TABLE thunderdome.diagram_version_approver;
-- +goose StatementEnd

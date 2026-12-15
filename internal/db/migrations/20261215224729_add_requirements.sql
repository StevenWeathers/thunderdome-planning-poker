-- +goose Up
-- +goose StatementBegin
-- a requirement is a work item type the traceability report is built on, which numbers its items with its own prefix
ALTER TABLE thunderdome.item_type
    ADD COLUMN is_requirement BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN key_prefix VARCHAR(10);

INSERT INTO thunderdome.item_type (name, type_key, description, color, hierarchy_level, is_requirement, key_prefix)
VALUES ('requirement', 'requirement', 'A need the work is built to satisfy', 'teal', 1, TRUE, 'REQ');

INSERT INTO thunderdome.item_status (name, status_key, description, color, is_initial, category, sort_order) VALUES
('draft', 'draft', 'Requirement is being written', 'violet', FALSE, 'todo', 12),
('approved', 'approved', 'Requirement is agreed and ready to be built', 'blue', FALSE, 'todo', 35),
('implemented', 'implemented', 'Requirement is built and waiting to be verified', 'amber', FALSE, 'in_progress', 45),
('verified', 'verified', 'Requirement is built and verified', 'emerald', FALSE, 'done', 85);

-- work satisfies and verifies requirements, and a requirement derives from another
ALTER TABLE thunderdome.project_item_link DROP CONSTRAINT project_item_link_link_type_check;
ALTER TABLE thunderdome.project_item_link ADD CONSTRAINT project_item_link_link_type_check
    CHECK (link_type IN ('blocks', 'duplicates', 'relates', 'satisfies', 'verifies', 'derives'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM thunderdome.project_item_link WHERE link_type IN ('satisfies', 'verifies', 'derives');
ALTER TABLE thunderdome.project_item_link DROP CONSTRAINT project_item_link_link_type_check;
ALTER TABLE thunderdome.project_item_link ADD CONSTRAINT project_item_link_link_type_check
    CHECK (link_type IN ('blocks', 'duplicates', 'relates'));

DELETE FROM thunderdome.item_status
WHERE status_key IN ('draft', 'approved', 'implemented', 'verified')
    AND organization_id IS NULL AND department_id IS NULL AND team_id IS NULL;
DELETE FROM thunderdome.project_item WHERE type_id IN (SELECT id FROM thunderdome.item_type WHERE is_requirement);
DELETE FROM thunderdome.item_type WHERE is_requirement;

-- the deferred item type and status checks of the deleted items run before the table changes
SET CONSTRAINTS ALL IMMEDIATE;
ALTER TABLE thunderdome.item_type DROP COLUMN key_prefix, DROP COLUMN is_requirement;
-- +goose StatementEnd

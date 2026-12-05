-- +goose Up
-- +goose StatementBegin
-- the status a pull request moves the work items it names to, by what happened to it. An event without a row moves
-- nothing.
CREATE TABLE thunderdome.project_code_status_rule (
    project_id UUID NOT NULL REFERENCES thunderdome.project(id) ON DELETE CASCADE,
    pr_event VARCHAR(10) NOT NULL CHECK (pr_event IN ('opened', 'merged', 'closed')),
    status_id UUID NOT NULL REFERENCES thunderdome.item_status(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, pr_event)
);

-- whether a pull request is a draft, so that it is known when one is made ready for review
ALTER TABLE thunderdome.project_item_code_link ADD COLUMN draft BOOLEAN NOT NULL DEFAULT false;

-- what made a change, empty for a person. Changes the code host and built in automation make have no user.
ALTER TABLE thunderdome.project_item_history
    ADD COLUMN source VARCHAR(16) CHECK (source IN ('codeHost', 'automation'));
UPDATE thunderdome.project_item_history SET source = 'codeHost' WHERE field = 'codeLinks' AND user_id IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE thunderdome.project_item_history DROP COLUMN source;
ALTER TABLE thunderdome.project_item_code_link DROP COLUMN draft;
DROP TABLE thunderdome.project_code_status_rule;
-- +goose StatementEnd

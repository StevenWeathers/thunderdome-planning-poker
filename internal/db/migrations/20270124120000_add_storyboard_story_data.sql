-- +goose Up
-- +goose StatementBegin
-- who a story is assigned to, and when it is due. Neither is set for the stories there are.
ALTER TABLE thunderdome.storyboard_story
    ADD COLUMN assignee_id uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    ADD COLUMN due_date date;

CREATE INDEX IF NOT EXISTS storyboard_story_assignee_id_idx ON thunderdome.storyboard_story USING btree (assignee_id);

-- the palette of labels of a storyboard
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_label (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    name character varying(32) NOT NULL,
    color character varying(32) NOT NULL DEFAULT 'gray',
    created_date timestamp with time zone DEFAULT now() NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS storyboard_label_name_idx ON thunderdome.storyboard_label USING btree (storyboard_id, lower(name));

CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_label (
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    label_id uuid NOT NULL REFERENCES thunderdome.storyboard_label(id) ON DELETE CASCADE,
    PRIMARY KEY (story_id, label_id)
);

CREATE INDEX IF NOT EXISTS storyboard_story_label_label_id_idx ON thunderdome.storyboard_story_label USING btree (label_id);

CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_criterion (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    text text NOT NULL,
    done boolean DEFAULT false NOT NULL,
    created_date timestamp with time zone DEFAULT now() NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_story_criterion_story_id_idx ON thunderdome.storyboard_story_criterion USING btree (story_id);
CREATE INDEX IF NOT EXISTS storyboard_story_criterion_storyboard_id_idx ON thunderdome.storyboard_story_criterion USING btree (storyboard_id);

-- story_id waits on depends_on_id, both stories of the storyboard
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_dependency (
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    depends_on_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    PRIMARY KEY (story_id, depends_on_id),
    CHECK (story_id <> depends_on_id)
);

CREATE INDEX IF NOT EXISTS storyboard_story_dependency_depends_on_id_idx ON thunderdome.storyboard_story_dependency USING btree (depends_on_id);
CREATE INDEX IF NOT EXISTS storyboard_story_dependency_storyboard_id_idx ON thunderdome.storyboard_story_dependency USING btree (storyboard_id);

-- files attached to a story. Their bytes are never in the database, they are kept in a directory or a bucket, which is
-- where storage_key says.
CREATE TABLE IF NOT EXISTS thunderdome.storyboard_story_attachment (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    storyboard_id uuid NOT NULL REFERENCES thunderdome.storyboard(id) ON DELETE CASCADE,
    story_id uuid NOT NULL REFERENCES thunderdome.storyboard_story(id) ON DELETE CASCADE,
    created_by uuid REFERENCES thunderdome.users(id) ON DELETE SET NULL,
    name text NOT NULL,
    content_type text NOT NULL,
    size bigint NOT NULL,
    storage text NOT NULL CHECK (storage <> 'database'),
    storage_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE INDEX IF NOT EXISTS storyboard_story_attachment_story_id_idx ON thunderdome.storyboard_story_attachment USING btree (story_id, created_at);
CREATE INDEX IF NOT EXISTS storyboard_story_attachment_storyboard_id_idx ON thunderdome.storyboard_story_attachment USING btree (storyboard_id);
CREATE INDEX IF NOT EXISTS storyboard_story_attachment_storage_key_idx ON thunderdome.storyboard_story_attachment USING btree (storage, storage_key);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.storyboard_story_attachment;
DROP TABLE IF EXISTS thunderdome.storyboard_story_dependency;
DROP TABLE IF EXISTS thunderdome.storyboard_story_criterion;
DROP TABLE IF EXISTS thunderdome.storyboard_story_label;
DROP TABLE IF EXISTS thunderdome.storyboard_label;
DROP INDEX IF EXISTS thunderdome.storyboard_story_assignee_id_idx;
ALTER TABLE thunderdome.storyboard_story DROP COLUMN due_date, DROP COLUMN assignee_id;
-- +goose StatementEnd

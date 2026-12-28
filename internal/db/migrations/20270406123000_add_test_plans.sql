-- +goose Up
-- a plan is a list of test cases to run, optionally for one release or one sprint
CREATE TABLE thunderdome.test_plan (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES thunderdome.project (id) ON DELETE CASCADE,
    name text NOT NULL,
    release_id uuid REFERENCES thunderdome.project_release (id) ON DELETE SET NULL,
    sprint_id uuid REFERENCES thunderdome.project_sprint (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (release_id IS NULL OR sprint_id IS NULL)
);
CREATE INDEX test_plan_project_id_idx ON thunderdome.test_plan (project_id);
CREATE INDEX test_plan_release_id_idx ON thunderdome.test_plan (release_id);
CREATE INDEX test_plan_sprint_id_idx ON thunderdome.test_plan (sprint_id);

CREATE TABLE thunderdome.test_plan_case (
    plan_id uuid NOT NULL REFERENCES thunderdome.test_plan (id) ON DELETE CASCADE,
    case_id uuid NOT NULL REFERENCES thunderdome.test_case (id) ON DELETE CASCADE,
    PRIMARY KEY (plan_id, case_id)
);
CREATE INDEX test_plan_case_case_id_idx ON thunderdome.test_plan_case (case_id);

-- one execution of a plan, against a build and environment
CREATE TABLE thunderdome.test_run (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES thunderdome.project (id) ON DELETE CASCADE,
    plan_id uuid NOT NULL REFERENCES thunderdome.test_plan (id) ON DELETE CASCADE,
    build text NOT NULL DEFAULT '',
    environment text NOT NULL DEFAULT '',
    closed_at timestamptz,
    created_by uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX test_run_project_id_idx ON thunderdome.test_run (project_id);
CREATE INDEX test_run_plan_id_idx ON thunderdome.test_run (plan_id);

CREATE TABLE thunderdome.test_run_case (
    run_id uuid NOT NULL REFERENCES thunderdome.test_run (id) ON DELETE CASCADE,
    case_id uuid NOT NULL REFERENCES thunderdome.test_case (id) ON DELETE CASCADE,
    PRIMARY KEY (run_id, case_id)
);
CREATE INDEX test_run_case_case_id_idx ON thunderdome.test_run_case (case_id);

-- what was found each time a case was recorded, with the case as the tester read it. A case with results can't be
-- deleted, which the missing ON DELETE makes sure of; checked at commit, so that a whole project can still be removed.
CREATE TABLE thunderdome.test_result (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL REFERENCES thunderdome.project (id) ON DELETE CASCADE,
    run_id uuid NOT NULL REFERENCES thunderdome.test_run (id) ON DELETE CASCADE,
    case_id uuid NOT NULL REFERENCES thunderdome.test_case (id) DEFERRABLE INITIALLY DEFERRED,
    status text NOT NULL CHECK (status IN ('passed', 'failed', 'blocked', 'skipped')),
    note text NOT NULL DEFAULT '',
    title text NOT NULL,
    preconditions text NOT NULL,
    steps jsonb NOT NULL,
    case_revision integer NOT NULL,
    recorded_by uuid REFERENCES thunderdome.users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX test_result_project_id_idx ON thunderdome.test_result (project_id);
CREATE INDEX test_result_run_case_idx ON thunderdome.test_result (run_id, case_id, created_at);
CREATE INDEX test_result_case_id_idx ON thunderdome.test_result (case_id);

-- a file of a result is one of its case's, and one removed from its case is hidden there while a result shows it
ALTER TABLE thunderdome.test_case_attachment
    ADD COLUMN result_id uuid REFERENCES thunderdome.test_result (id) ON DELETE CASCADE,
    ADD COLUMN removed_at timestamptz;
CREATE INDEX test_case_attachment_result_id_idx ON thunderdome.test_case_attachment (result_id);

CREATE TABLE thunderdome.test_result_file (
    result_id uuid NOT NULL REFERENCES thunderdome.test_result (id) ON DELETE CASCADE,
    attachment_id uuid NOT NULL REFERENCES thunderdome.test_case_attachment (id) DEFERRABLE INITIALLY DEFERRED,
    PRIMARY KEY (result_id, attachment_id)
);
CREATE INDEX test_result_file_attachment_id_idx ON thunderdome.test_result_file (attachment_id);

-- +goose Down
DROP TABLE thunderdome.test_result_file;
DELETE FROM thunderdome.test_case_attachment WHERE result_id IS NOT NULL OR removed_at IS NOT NULL;
ALTER TABLE thunderdome.test_case_attachment DROP COLUMN result_id, DROP COLUMN removed_at;
DROP TABLE thunderdome.test_result;
DROP TABLE thunderdome.test_run_case;
DROP TABLE thunderdome.test_run;
DROP TABLE thunderdome.test_plan_case;
DROP TABLE thunderdome.test_plan;

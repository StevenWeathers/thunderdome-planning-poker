-- +goose Up
-- +goose StatementBegin

-- Counts of the application as of each UTC day, kept indefinitely so that usage over time outlasts what is deleted.
-- estimated is set on days filled in afterwards from the records that still existed.
CREATE TABLE thunderdome.daily_stat (
    day date NOT NULL,
    metric text NOT NULL,
    value bigint NOT NULL,
    estimated boolean NOT NULL DEFAULT false,
    PRIMARY KEY (day, metric)
);

-- Only how many records were made can be told of the past, not totals or who was active. Today is left to the job.
INSERT INTO thunderdome.daily_stat (day, metric, value, estimated)
SELECT (created AT TIME ZONE 'UTC')::date, metric, COUNT(*), true
FROM (
    SELECT CASE WHEN email IS NULL THEN 'users_guest_new' ELSE 'users_registered_new' END AS metric,
        created_date AS created
    FROM thunderdome.users
    UNION ALL SELECT 'organizations_new', created_date FROM thunderdome.organization
    UNION ALL SELECT 'teams_new', created_date FROM thunderdome.team
    UNION ALL SELECT 'projects_new', created_at FROM thunderdome.project
    UNION ALL SELECT 'games_new', created_date FROM thunderdome.poker
    UNION ALL SELECT 'retros_new', created_date FROM thunderdome.retro
    UNION ALL SELECT 'storyboards_new', created_date FROM thunderdome.storyboard
    UNION ALL SELECT 'work_items_new', created_at FROM thunderdome.project_item
    UNION ALL SELECT 'wiki_pages_new', created_at FROM thunderdome.wiki_page
) records
WHERE created < date_trunc('day', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
GROUP BY 1, 2;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE thunderdome.daily_stat;
-- +goose StatementEnd

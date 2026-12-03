-- +goose Up
-- +goose StatementBegin
-- invites whose emailed link has to be sent again, as links used to be the invite's ID and now are a code
CREATE TABLE thunderdome.invite_send (
    kind VARCHAR(16) NOT NULL CHECK (kind IN ('TEAM', 'ORGANIZATION', 'DEPARTMENT', 'PROJECT')),
    invite_id UUID NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error VARCHAR(500) NOT NULL DEFAULT '',
    last_attempt_date TIMESTAMPTZ,
    sent_date TIMESTAMPTZ,
    created_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (kind, invite_id)
);

-- every invite still pending gets the 30 days invites now last and is queued to have its link sent again
WITH extended AS (
    UPDATE thunderdome.team_user_invite SET expire_date = NOW() + INTERVAL '30 days'
    WHERE expire_date > NOW() RETURNING invite_id, expire_date
), notified AS (
    UPDATE thunderdome.notification n SET expire_date = e.expire_date
    FROM extended e WHERE n.reference_id = e.invite_id AND n.type = 'TEAM_INVITE'
)
INSERT INTO thunderdome.invite_send (kind, invite_id) SELECT 'TEAM', invite_id FROM extended;

WITH extended AS (
    UPDATE thunderdome.organization_user_invite SET expire_date = NOW() + INTERVAL '30 days'
    WHERE expire_date > NOW() RETURNING invite_id, expire_date
), notified AS (
    UPDATE thunderdome.notification n SET expire_date = e.expire_date
    FROM extended e WHERE n.reference_id = e.invite_id AND n.type = 'ORGANIZATION_INVITE'
)
INSERT INTO thunderdome.invite_send (kind, invite_id) SELECT 'ORGANIZATION', invite_id FROM extended;

WITH extended AS (
    UPDATE thunderdome.department_user_invite SET expire_date = NOW() + INTERVAL '30 days'
    WHERE expire_date > NOW() RETURNING invite_id, expire_date
), notified AS (
    UPDATE thunderdome.notification n SET expire_date = e.expire_date
    FROM extended e WHERE n.reference_id = e.invite_id AND n.type = 'DEPARTMENT_INVITE'
)
INSERT INTO thunderdome.invite_send (kind, invite_id) SELECT 'DEPARTMENT', invite_id FROM extended;

WITH extended AS (
    UPDATE thunderdome.project_user_invite SET expire_date = NOW() + INTERVAL '30 days'
    WHERE expire_date > NOW() RETURNING invite_id, expire_date
), notified AS (
    UPDATE thunderdome.notification n SET expire_date = e.expire_date
    FROM extended e WHERE n.reference_id = e.invite_id AND n.type = 'PROJECT_INVITE'
)
INSERT INTO thunderdome.invite_send (kind, invite_id) SELECT 'PROJECT', invite_id FROM extended;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.invite_send;
-- +goose StatementEnd

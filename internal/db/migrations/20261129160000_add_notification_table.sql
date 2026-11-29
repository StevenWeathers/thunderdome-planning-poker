-- +goose Up
-- +goose StatementBegin
CREATE TABLE thunderdome.notification (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES thunderdome.users(id) ON DELETE CASCADE,
    type character varying(64) NOT NULL,
    -- what the notification is about, without a foreign key since the table it points to depends on the type
    reference_id uuid,
    data jsonb DEFAULT '{}'::jsonb NOT NULL,
    read_date timestamp with time zone,
    dismissed_date timestamp with time zone,
    created_date timestamp with time zone DEFAULT now() NOT NULL,
    expire_date timestamp with time zone DEFAULT (now() + '30 days'::interval) NOT NULL,
    UNIQUE (user_id, type, reference_id)
);

CREATE OR REPLACE FUNCTION thunderdome.prune_notifications() RETURNS trigger
    LANGUAGE plpgsql
AS $$
BEGIN
    DELETE FROM thunderdome.notification WHERE expire_date < NOW();
    RETURN NULL;
END;
$$;
CREATE TRIGGER prune_notifications AFTER INSERT ON thunderdome.notification
    FOR EACH STATEMENT EXECUTE FUNCTION thunderdome.prune_notifications();

-- notify registered users of the invites already waiting for them
INSERT INTO thunderdome.notification (user_id, type, reference_id, data, created_date, expire_date)
SELECT u.id, 'ORGANIZATION_INVITE', i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.created_date, i.expire_date
FROM thunderdome.organization_user_invite i
JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
JOIN thunderdome.organization p ON p.id = i.organization_id
WHERE i.expire_date > CURRENT_TIMESTAMP;
INSERT INTO thunderdome.notification (user_id, type, reference_id, data, created_date, expire_date)
SELECT u.id, 'DEPARTMENT_INVITE', i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.created_date, i.expire_date
FROM thunderdome.department_user_invite i
JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
JOIN thunderdome.organization_department p ON p.id = i.department_id
WHERE i.expire_date > CURRENT_TIMESTAMP;
INSERT INTO thunderdome.notification (user_id, type, reference_id, data, created_date, expire_date)
SELECT u.id, 'TEAM_INVITE', i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.created_date, i.expire_date
FROM thunderdome.team_user_invite i
JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
JOIN thunderdome.team p ON p.id = i.team_id
WHERE i.expire_date > CURRENT_TIMESTAMP;
INSERT INTO thunderdome.notification (user_id, type, reference_id, data, created_date, expire_date)
SELECT u.id, 'PROJECT_INVITE', i.invite_id, jsonb_build_object('name', p.name, 'role', i.role), i.created_date, i.expire_date
FROM thunderdome.project_user_invite i
JOIN thunderdome.users u ON LOWER(u.email) = LOWER(i.email) AND u.type <> 'GUEST'
JOIN thunderdome.project p ON p.id = i.project_id
WHERE i.expire_date > CURRENT_TIMESTAMP;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS thunderdome.notification;
DROP FUNCTION IF EXISTS thunderdome.prune_notifications();
-- +goose StatementEnd

-- +goose Up
-- A reporting link is kept while either end is disabled, and grants nothing until both are active again. An end is
-- disabled in the organization, or in the department whose role the link is under. It is worked out as it is read.
CREATE VIEW thunderdome.reporting_link_state AS
SELECT l.id, l.organization_id, l.user_id, l.lead_id, l.role_id, l.role_name, l.role_kind, l.is_primary,
    l.started_at, l.ended_at, l.review_history,
    EXISTS (SELECT 1 FROM thunderdome.organization_user o
            WHERE o.organization_id = l.organization_id AND o.user_id = l.user_id AND o.disabled_date IS NOT NULL)
        OR EXISTS (SELECT 1 FROM thunderdome.organization_role r
            JOIN thunderdome.department_user d ON d.department_id = r.department_id
            WHERE r.id = l.role_id AND d.user_id = l.user_id AND d.disabled_date IS NOT NULL) AS user_disabled,
    EXISTS (SELECT 1 FROM thunderdome.organization_user o
            WHERE o.organization_id = l.organization_id AND o.user_id = l.lead_id AND o.disabled_date IS NOT NULL)
        OR EXISTS (SELECT 1 FROM thunderdome.organization_role r
            JOIN thunderdome.department_user d ON d.department_id = r.department_id
            WHERE r.id = l.role_id AND d.user_id = l.lead_id AND d.disabled_date IS NOT NULL) AS lead_disabled
FROM thunderdome.organization_reporting_link l;

CREATE VIEW thunderdome.active_reporting_link AS
SELECT id, organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary, started_at, ended_at,
    review_history
FROM thunderdome.reporting_link_state
WHERE NOT user_disabled AND NOT lead_disabled;

-- +goose Down
DROP VIEW thunderdome.active_reporting_link;
DROP VIEW thunderdome.reporting_link_state;

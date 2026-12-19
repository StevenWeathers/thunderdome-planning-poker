package team

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// OrganizationStructureSettings gets how the organization uses roles and reporting lines
func (d *OrganizationService) OrganizationStructureSettings(ctx context.Context, organizationID string) (*thunderdome.OrganizationStructureSettings, error) {
	settings := &thunderdome.OrganizationStructureSettings{}
	if err := d.DB.QueryRowContext(ctx,
		`SELECT structure_enabled, structure_tree_admins_only FROM thunderdome.organization WHERE id = $1;`, organizationID,
	).Scan(&settings.Enabled, &settings.TreeAdminsOnly); err != nil {
		return nil, fmt.Errorf("organization structure settings query error: %v", err)
	}

	return settings, nil
}

// OrganizationStructureSet changes how roles and reporting lines are used, what was recorded is kept either way
func (d *OrganizationService) OrganizationStructureSet(ctx context.Context, actorID string, organizationID string, settings thunderdome.OrganizationStructureSettings) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		var enabled bool
		if err := tx.QueryRowContext(ctx,
			`SELECT structure_enabled FROM thunderdome.organization WHERE id = $1 FOR UPDATE;`, organizationID,
		).Scan(&enabled); err != nil {
			return fmt.Errorf("organization structure query error: %v", err)
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization
			SET structure_enabled = $2, structure_tree_admins_only = $3, updated_date = NOW()
			WHERE id = $1;`,
			organizationID, settings.Enabled, settings.TreeAdminsOnly,
		); err != nil {
			return fmt.Errorf("organization structure set query error: %v", err)
		}
		if enabled == settings.Enabled {
			return nil
		}
		action := thunderdome.StructureDisabled
		if settings.Enabled {
			action = thunderdome.StructureEnabled
		}

		return logStructure(ctx, tx, organizationID, actorID, action, "", "")
	})
}

// managesMembers is true of an admin of the organization or of one of its departments
func managesMembers(ctx context.Context, db *sql.DB, organizationID string, userID string) (bool, error) {
	var manages bool
	if err := db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.active_organization_user
				WHERE organization_id = $1 AND user_id = $2 AND role = 'ADMIN')
			OR EXISTS (SELECT 1 FROM thunderdome.active_department_user du
				JOIN thunderdome.organization_department od ON od.id = du.department_id
				WHERE od.organization_id = $1 AND du.user_id = $2 AND du.role = 'ADMIN');`,
		organizationID, userID,
	).Scan(&manages); err != nil {
		return false, fmt.Errorf("manages members query error: %v", err)
	}

	return manages, nil
}

// OrganizationReportingList gets the links the viewer may see, each member's primary link first
func (d *OrganizationService) OrganizationReportingList(ctx context.Context, organizationID string, viewerID string, globalAdmin bool) ([]*thunderdome.OrganizationReportingLink, error) {
	links, err := reportingLinks(ctx, d.DB, organizationID)
	if err != nil {
		return nil, err
	}
	viewable, err := structureViewable(ctx, d.DB, organizationID, viewerID, globalAdmin, activeLinks(links))
	if err != nil {
		return nil, err
	}
	admin := globalAdmin
	if !admin {
		if admin, err = managesMembers(ctx, d.DB, organizationID, viewerID); err != nil {
			return nil, err
		}
	}
	// who is disabled is for those who manage members, so that they can see who has a disabled lead
	if !admin {
		links = activeLinks(links)
	}
	if viewable == nil {
		return links, nil
	}

	return slices.DeleteFunc(links, func(l *thunderdome.OrganizationReportingLink) bool {
		// a disabled lead is no longer among a department admin's people
		return !viewable[l.UserID] || (!viewable[l.LeadID] && !l.LeadDisabled)
	}), nil
}

// activeLinks leaves out the links with a disabled end, which grant nothing and aren't shown to others
func activeLinks(links []*thunderdome.OrganizationReportingLink) []*thunderdome.OrganizationReportingLink {
	return slices.DeleteFunc(slices.Clone(links), func(l *thunderdome.OrganizationReportingLink) bool {
		return l.UserDisabled || l.LeadDisabled
	})
}

// reportingLinks gets the links in place, each member's primary link first
func reportingLinks(ctx context.Context, db *sql.DB, organizationID string) ([]*thunderdome.OrganizationReportingLink, error) {
	links := make([]*thunderdome.OrganizationReportingLink, 0)

	rows, err := db.QueryContext(ctx,
		`SELECT l.id, l.user_id, u.name, l.lead_id, lead.name, COALESCE(l.role_id::text, ''),
			COALESCE(r.name, l.role_name), l.role_kind, l.is_primary, l.started_at, l.review_history,
			l.user_disabled, l.lead_disabled
		FROM thunderdome.reporting_link_state l
		JOIN thunderdome.users u ON u.id = l.user_id
		JOIN thunderdome.users lead ON lead.id = l.lead_id
		LEFT JOIN thunderdome.organization_role r ON r.id = l.role_id
		WHERE l.organization_id = $1 AND l.ended_at IS NULL
		ORDER BY lower(u.name), l.user_id, l.is_primary DESC, l.role_kind, lower(lead.name);`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("organization reporting list query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		l := &thunderdome.OrganizationReportingLink{}
		if err := rows.Scan(&l.ID, &l.UserID, &l.UserName, &l.LeadID, &l.LeadName, &l.RoleID,
			&l.RoleName, &l.RoleKind, &l.IsPrimary, &l.StartedAt, &l.ReviewHistory,
			&l.UserDisabled, &l.LeadDisabled); err != nil {
			return nil, fmt.Errorf("organization reporting list scan error: %v", err)
		}
		links = append(links, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization reporting list rows error: %v", err)
	}

	return links, nil
}

// OrganizationReportingAdd links each of the members to a lead under a role the lead holds, all of them or none.
// A reporting link is primary when asked to be, or when the member has no primary link yet.
func (d *OrganizationService) OrganizationReportingAdd(ctx context.Context, actorID string, organizationID string, userIDs []string, leadID string, roleID string, primary bool, scope ...string) error {
	if slices.Contains(userIDs, leadID) {
		return thunderdome.ErrOrganizationReportingSelf
	}

	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		// loops can only be ruled out while no other link is being added
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var roleName, roleKind, departmentID string
		err := tx.QueryRowContext(ctx,
			`SELECT r.name, r.kind, COALESCE(r.department_id::text, '') FROM thunderdome.organization_user_role ur
			JOIN thunderdome.organization_role r ON r.id = ur.role_id
			WHERE ur.organization_id = $1 AND ur.user_id = $2 AND ur.role_id = $3;`,
			organizationID, leadID, roleID,
		).Scan(&roleName, &roleKind, &departmentID)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOrganizationLeadWithoutRole
		} else if err != nil {
			return fmt.Errorf("organization reporting role query error: %v", err)
		}
		reporting := roleKind == thunderdome.OrganizationRoleKindReporting
		// a department, when given, links only under its own roles
		if len(scope) > 0 && scope[0] != departmentID {
			return thunderdome.ErrOrganizationRoleNotFound
		}
		if departmentID != "" {
			var outside bool
			if err := tx.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM unnest($2::text[]::uuid[]) AS people(id)
					WHERE NOT EXISTS (SELECT 1 FROM thunderdome.active_department_user du
						WHERE du.department_id = $1 AND du.user_id = people.id));`,
				departmentID, append([]string{leadID}, userIDs...),
			).Scan(&outside); err != nil {
				return fmt.Errorf("organization reporting department query error: %v", err)
			}
			if outside {
				return thunderdome.ErrOrganizationNotInDepartment
			}
		}

		var members int
		if err := tx.QueryRowContext(ctx,
			`SELECT count(*) FROM thunderdome.active_organization_user
			WHERE organization_id = $1 AND user_id = ANY($2::text[]::uuid[]);`,
			organizationID, append([]string{leadID}, userIDs...),
		).Scan(&members); err != nil {
			return fmt.Errorf("organization reporting member query error: %v", err)
		}
		if members != len(userIDs)+1 {
			return thunderdome.ErrOrganizationMemberNotFound
		}

		for _, userID := range userIDs {
			if reporting {
				loop, err := reportsTo(ctx, tx, organizationID, leadID, userID)
				if err != nil {
					return err
				}
				if loop {
					return thunderdome.ErrOrganizationReportingLoop
				}
				if primary {
					if _, err := tx.ExecContext(ctx,
						`UPDATE thunderdome.organization_reporting_link SET is_primary = FALSE
						WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary
							AND ($3::text = '' OR role_id IN (SELECT id FROM thunderdome.organization_role
								WHERE department_id = NULLIF($3, '')::uuid));`,
						organizationID, userID, scopeID(scope),
					); err != nil {
						return fmt.Errorf("organization reporting primary query error: %v", err)
					}
				}
			}

			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.organization_reporting_link
					(organization_id, user_id, lead_id, role_id, role_name, role_kind, is_primary)
				VALUES ($1, $2, $3, $4, $5, $6, $7 AND NOT EXISTS (
					SELECT 1 FROM thunderdome.organization_reporting_link
					WHERE organization_id = $1 AND user_id = $2 AND ended_at IS NULL AND is_primary));`,
				organizationID, userID, leadID, roleID, roleName, roleKind, reporting,
			); err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) && pgErr.Code == "23505" {
					return thunderdome.ErrOrganizationReportingExists
				}
				return fmt.Errorf("organization reporting insert query error: %v", err)
			}

			if err := logStructureLink(ctx, tx, organizationID, actorID, thunderdome.StructureLinkAdded, userID, leadID, roleName); err != nil {
				return err
			}
		}

		return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged,
			append([]string{leadID}, userIDs...))
	})
}

// reportsTo is whether userID reports to leadID, directly or through others
func reportsTo(ctx context.Context, tx *sql.Tx, organizationID string, userID string, leadID string) (bool, error) {
	var found bool
	if err := tx.QueryRowContext(ctx,
		`WITH RECURSIVE above AS (
			SELECT $2::uuid AS id
			UNION
			SELECT l.lead_id FROM above
			JOIN thunderdome.organization_reporting_link l ON l.organization_id = $1 AND l.user_id = above.id
				AND l.ended_at IS NULL AND l.role_kind = 'reporting'
		)
		SELECT EXISTS (SELECT 1 FROM above WHERE id = $3::uuid);`,
		organizationID, userID, leadID,
	).Scan(&found); err != nil {
		return false, fmt.Errorf("organization reporting loop query error: %v", err)
	}

	return found, nil
}

// OrganizationReportingSetReviewHistory lets a lead read the reviews of cycles set up before their link, or stops it.
// No one can give that to themselves.
func (d *OrganizationService) OrganizationReportingSetReviewHistory(ctx context.Context, actorID string,
	organizationID string, linkID string, granted bool,
) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		var userID, leadID, roleName string
		var was bool
		err := tx.QueryRowContext(ctx,
			`SELECT user_id, lead_id, role_name, review_history FROM thunderdome.organization_reporting_link
			WHERE organization_id = $1 AND id = $2 AND ended_at IS NULL FOR UPDATE;`,
			organizationID, linkID,
		).Scan(&userID, &leadID, &roleName, &was)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOrganizationReportingNotFound
		} else if err != nil {
			return fmt.Errorf("organization reporting review history query error: %v", err)
		}
		if granted && leadID == actorID {
			return thunderdome.ErrOrganizationReviewHistorySelf
		}
		if granted == was {
			return nil
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.organization_reporting_link SET review_history = $2 WHERE id = $1;`,
			linkID, granted,
		); err != nil {
			return fmt.Errorf("organization reporting review history error: %v", err)
		}
		action := thunderdome.StructureHistoryRevoked
		if granted {
			action = thunderdome.StructureHistoryGranted
		}

		return logStructureLink(ctx, tx, organizationID, actorID, action, userID, leadID, roleName)
	})
}

// OrganizationReportingSetPrimary makes a reporting link the member's primary one
func (d *OrganizationService) OrganizationReportingSetPrimary(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		var userID, leadID, roleName string
		var primary bool
		err := tx.QueryRowContext(ctx,
			`SELECT user_id, lead_id, role_name, is_primary FROM thunderdome.organization_reporting_link
			WHERE organization_id = $1 AND id = $2 AND ended_at IS NULL AND role_kind = 'reporting';`,
			organizationID, linkID,
		).Scan(&userID, &leadID, &roleName, &primary)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrOrganizationReportingNotFound
		} else if err != nil {
			return fmt.Errorf("organization reporting query error: %v", err)
		}
		if len(scope) > 0 {
			var own, outside bool
			if err := tx.QueryRowContext(ctx,
				`SELECT
					EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link l
						JOIN thunderdome.organization_role r ON r.id = l.role_id
						WHERE l.id = $2 AND r.department_id = $3),
					EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link l
						LEFT JOIN thunderdome.organization_role r ON r.id = l.role_id
						WHERE l.organization_id = $1 AND l.user_id = $4 AND l.ended_at IS NULL AND l.is_primary
							AND r.department_id IS DISTINCT FROM $3::uuid);`,
				organizationID, linkID, scope[0], userID,
			).Scan(&own, &outside); err != nil {
				return fmt.Errorf("organization reporting department query error: %v", err)
			}
			if !own {
				return thunderdome.ErrOrganizationReportingNotFound
			}
			if outside {
				return thunderdome.ErrOrganizationPrimaryOutsideDepartment
			}
		}
		if primary {
			return nil
		}

		// two statements, as a member can't have two primary links even for a moment
		for _, query := range []string{
			`UPDATE thunderdome.organization_reporting_link SET is_primary = FALSE
			WHERE organization_id = $1 AND is_primary AND ended_at IS NULL AND user_id =
				(SELECT user_id FROM thunderdome.organization_reporting_link WHERE id = $2);`,
			`UPDATE thunderdome.organization_reporting_link SET is_primary = TRUE
			WHERE organization_id = $1 AND id = $2;`,
		} {
			if _, err := tx.ExecContext(ctx, query, organizationID, linkID); err != nil {
				return fmt.Errorf("organization reporting primary query error: %v", err)
			}
		}

		if err := logStructureLink(ctx, tx, organizationID, actorID, thunderdome.StructureLinkPrimary, userID, leadID, roleName); err != nil {
			return err
		}

		return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged,
			[]string{userID, leadID})
	})
}

// OrganizationReportingEnd ends a link, which stays in the history
func (d *OrganizationService) OrganizationReportingEnd(ctx context.Context, actorID string, organizationID string, linkID string, scope ...string) error {
	return inTx(ctx, d.DB, func(tx *sql.Tx) error {
		if err := lockOrganization(ctx, tx, organizationID, "FOR UPDATE"); err != nil {
			return err
		}

		ended, err := endLinks(ctx, tx, organizationID, actorID,
			`id = $3::uuid AND ($4::text = '' OR role_id IN
				(SELECT id FROM thunderdome.organization_role WHERE department_id = NULLIF($4, '')::uuid))`,
			linkID, scopeID(scope))
		if err != nil {
			return err
		}
		if len(ended) == 0 {
			return thunderdome.ErrOrganizationReportingNotFound
		}

		return notifyStructure(ctx, tx, organizationID, actorID, thunderdome.NotificationTypeOrgReportingChanged,
			linkPeople(ended))
	})
}

// scopeID is the department a change is limited to, empty when it isn't
func scopeID(scope []string) string {
	if len(scope) == 0 {
		return ""
	}

	return scope[0]
}

type endedLink struct {
	userID, leadID string
}

func linkPeople(links []endedLink) []string {
	people := make([]string, 0, len(links)*2)
	for _, l := range links {
		people = append(people, l.userID, l.leadID)
	}

	return people
}

// endLinks ends the links in place that match the condition, which takes its arguments from $3, logs each and gives
// those who lost their primary link the oldest reporting link they have left
func endLinks(ctx context.Context, tx *sql.Tx, organizationID string, actorID string, condition string, args ...any) ([]endedLink, error) {
	rows, err := tx.QueryContext(ctx,
		`WITH ended AS (
			UPDATE thunderdome.organization_reporting_link SET ended_at = NOW()
			WHERE organization_id = $1 AND ended_at IS NULL AND `+condition+`
			RETURNING user_id, lead_id, role_name
		), logged AS (
			INSERT INTO thunderdome.organization_structure_log (organization_id, actor_id, action, user_id, lead_id, role_name)
			SELECT $1, NULLIF($2::text, '')::uuid, '`+thunderdome.StructureLinkEnded+`', user_id, lead_id, role_name FROM ended
		)
		SELECT user_id, lead_id FROM ended;`,
		append([]any{organizationID, actorID}, args...)...,
	)
	if err != nil {
		return nil, fmt.Errorf("organization reporting end query error: %v", err)
	}
	defer rows.Close()

	ended := make([]endedLink, 0)
	for rows.Next() {
		var l endedLink
		if err := rows.Scan(&l.userID, &l.leadID); err != nil {
			return nil, fmt.Errorf("organization reporting end scan error: %v", err)
		}
		ended = append(ended, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization reporting end rows error: %v", err)
	}
	if len(ended) == 0 {
		return ended, nil
	}

	return ended, promotePrimaryLinks(ctx, tx, organizationID)
}

// promotePrimaryLinks gives everyone who reports to someone, without a primary link, their oldest reporting link as it
func promotePrimaryLinks(ctx context.Context, tx *sql.Tx, organizationID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.organization_reporting_link SET is_primary = TRUE
		WHERE id IN (
			SELECT DISTINCT ON (l.user_id) l.id
			FROM thunderdome.organization_reporting_link l
			WHERE l.organization_id = $1 AND l.ended_at IS NULL AND l.role_kind = 'reporting'
				AND NOT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link p
					WHERE p.organization_id = $1 AND p.user_id = l.user_id AND p.ended_at IS NULL AND p.is_primary)
			ORDER BY l.user_id, l.started_at, l.id
		);`,
		organizationID,
	); err != nil {
		return fmt.Errorf("organization reporting promote query error: %v", err)
	}

	return nil
}

// notifyStructure tells the members among userIDs, other than the actor, once. A newer notice replaces the last.
func notifyStructure(ctx context.Context, tx *sql.Tx, organizationID string, actorID string, notificationType string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.notification (user_id, type, reference_id, data)
		SELECT u.id, $3::text, o.id, jsonb_build_object('name', o.name)
		FROM thunderdome.organization o
		JOIN thunderdome.active_organization_user ou ON ou.organization_id = o.id
		JOIN thunderdome.users u ON u.id = ou.user_id
		WHERE o.id = $1 AND o.structure_enabled AND u.id = ANY($4::text[]::uuid[]) AND u.type <> 'GUEST'
			AND u.id IS DISTINCT FROM NULLIF($2::text, '')::uuid
		ON CONFLICT (user_id, type, reference_id, target_id) DO UPDATE SET id = EXCLUDED.id, data = EXCLUDED.data,
			expire_date = EXCLUDED.expire_date, created_date = NOW(), read_date = NULL, dismissed_date = NULL;`,
		organizationID, actorID, notificationType, userIDs,
	); err != nil {
		return fmt.Errorf("organization structure notify error: %v", err)
	}

	return nil
}

// endMemberLinks ends the links of someone leaving the organization, whose reports are then without that lead.
// The organization's admins are told when anyone reported to them.
func endMemberLinks(ctx context.Context, tx *sql.Tx, organizationID string, userID string) error {
	var reports bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.organization_reporting_link
		WHERE organization_id = $1 AND lead_id = $2 AND ended_at IS NULL AND role_kind = 'reporting');`,
		organizationID, userID,
	).Scan(&reports); err != nil {
		return fmt.Errorf("organization reporting reports query error: %v", err)
	}

	ended, err := endLinks(ctx, tx, organizationID, "", `(user_id = $3::uuid OR lead_id = $3::uuid)`, userID)
	if err != nil {
		return err
	}

	others := slices.DeleteFunc(linkPeople(ended), func(id string) bool { return id == userID })
	if err := notifyStructure(ctx, tx, organizationID, "", thunderdome.NotificationTypeOrgReportingChanged, others); err != nil {
		return err
	}
	if !reports {
		return nil
	}

	var admins []string
	rows, err := tx.QueryContext(ctx,
		`SELECT user_id FROM thunderdome.active_organization_user
		WHERE organization_id = $1 AND role = 'ADMIN' AND user_id <> $2;`,
		organizationID, userID,
	)
	if err != nil {
		return fmt.Errorf("organization admins query error: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("organization admins scan error: %v", err)
		}
		admins = append(admins, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("organization admins rows error: %v", err)
	}

	return notifyStructure(ctx, tx, organizationID, "", thunderdome.NotificationTypeOrgReportsUnassigned, admins)
}

// logStructure records a change to the organization's roles, or to the member userID
func logStructure(ctx context.Context, tx *sql.Tx, organizationID string, actorID string, action string, userID string, roleName string) error {
	return logStructureLink(ctx, tx, organizationID, actorID, action, userID, "", roleName)
}

func logStructureLink(ctx context.Context, tx *sql.Tx, organizationID string, actorID string, action string, userID string, leadID string, roleName string) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.organization_structure_log (organization_id, actor_id, action, user_id, lead_id, role_name)
		VALUES ($1, NULLIF($2::text, '')::uuid, $3, NULLIF($4::text, '')::uuid, NULLIF($5::text, '')::uuid, $6);`,
		organizationID, actorID, action, userID, leadID, roleName,
	); err != nil {
		return fmt.Errorf("organization structure log query error: %v", err)
	}

	return nil
}

// OrganizationStructureLog gets the newest changes the viewer may see: all of them for an admin of the organization,
// those about the people in their departments for a department admin, and otherwise none
func (d *OrganizationService) OrganizationStructureLog(ctx context.Context, organizationID string, viewerID string, admin bool) ([]*thunderdome.OrganizationStructureLogEntry, error) {
	entries := make([]*thunderdome.OrganizationStructureLogEntry, 0)

	rows, err := d.DB.QueryContext(ctx,
		`WITH departments AS (
			SELECT d.id FROM thunderdome.organization_department d
			JOIN thunderdome.active_department_user du ON du.department_id = d.id
			WHERE d.organization_id = $1 AND du.user_id = $2 AND du.role = 'ADMIN'
		), people AS (
			SELECT user_id FROM thunderdome.department_user WHERE department_id IN (SELECT id FROM departments)
			UNION
			SELECT tu.user_id FROM thunderdome.team_user tu
			JOIN thunderdome.team t ON t.id = tu.team_id
			WHERE t.department_id IN (SELECT id FROM departments)
		)
		SELECT l.id, l.action, COALESCE(actor.name, ''), COALESCE(u.name, ''), COALESCE(lead.name, ''),
			l.role_name, l.created_at
		FROM thunderdome.organization_structure_log l
		LEFT JOIN thunderdome.users actor ON actor.id = l.actor_id
		LEFT JOIN thunderdome.users u ON u.id = l.user_id
		LEFT JOIN thunderdome.users lead ON lead.id = l.lead_id
		WHERE l.organization_id = $1 AND ($3::boolean
			OR l.user_id IN (SELECT user_id FROM people) OR l.lead_id IN (SELECT user_id FROM people))
		ORDER BY l.created_at DESC, l.id
		LIMIT $4;`,
		organizationID, viewerID, admin, thunderdome.OrganizationStructureLogMax,
	)
	if err != nil {
		return nil, fmt.Errorf("organization structure log query error: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		e := &thunderdome.OrganizationStructureLogEntry{}
		if err := rows.Scan(&e.ID, &e.Action, &e.ActorName, &e.UserName, &e.LeadName, &e.RoleName, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("organization structure log scan error: %v", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("organization structure log rows error: %v", err)
	}

	return entries, nil
}

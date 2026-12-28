package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// organizationOf is the organization that what has the ID $1 is in, or is, whatever kind of scope it is
const organizationOf = `(SELECT id FROM thunderdome.organization WHERE id = $1
	UNION ALL SELECT organization_id FROM thunderdome.organization_department WHERE id = $1
	UNION ALL SELECT COALESCE(t.organization_id, od.organization_id) FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id WHERE t.id = $1
	UNION ALL SELECT COALESCE(p.organization_id, t.organization_id, od.organization_id) FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		WHERE p.id = $1)`

// places selects where the risks of what has the ID $1 may go in its organization, and whether the user $2
// administers each. Nothing is offered to a risk outside an organization.
func places() string {
	org := organizationOf
	administersProject := projectAdmin() + `
		OR EXISTS (SELECT 1 FROM thunderdome.active_project_user x
			WHERE x.project_id = p.id AND x.user_id = {user} AND x.role = 'ADMIN')`

	return strings.ReplaceAll(`SELECT pl.kind, pl.id, pl.name, pl.organization_id, pl.department_id, pl.admin FROM (
		SELECT 'organization' AS kind, o.id, o.name, '' AS organization_id, '' AS department_id,
			`+orgAdmin("o.id")+` AS admin
		FROM thunderdome.organization o WHERE o.id = `+org+`
		UNION ALL SELECT 'department', d.id, d.name, d.organization_id::text, '',
			`+departmentAdmin("d.id")+` OR `+orgAdmin("d.organization_id")+`
		FROM thunderdome.organization_department d WHERE d.organization_id = `+org+`
		UNION ALL SELECT 'team', t.id, t.name, COALESCE(t.organization_id, od.organization_id)::text,
			COALESCE(t.department_id::text, ''),
			EXISTS (SELECT 1 FROM thunderdome.active_team_user x
				WHERE x.team_id = t.id AND x.user_id = {user} AND x.role = 'ADMIN')
			OR `+departmentAdmin("t.department_id")+`
			OR `+orgAdmin("COALESCE(t.organization_id, od.organization_id)")+`
		FROM thunderdome.team t
		LEFT JOIN thunderdome.organization_department od ON od.id = t.department_id
		WHERE COALESCE(t.organization_id, od.organization_id) = `+org+`
		UNION ALL SELECT 'project', p.id, p.name, '', '', `+administersProject+`
		FROM thunderdome.project p
		LEFT JOIN thunderdome.team t ON t.id = p.team_id
		LEFT JOIN thunderdome.organization_department od ON od.id = COALESCE(p.department_id, t.department_id)
		WHERE p.archived_at IS NULL
			AND COALESCE(p.organization_id, t.organization_id, od.organization_id) = `+org+`
	) pl WHERE pl.id <> $1`, "{user}", "$2::uuid")
}

// ListRiskMoveTargets lists where an admin of the risk's scope may move it: what they also administer in its
// organization
func (s *Service) ListRiskMoveTargets(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, projects bool) ([]*thunderdome.RiskSource, error) {
	r, err := s.GetRisk(ctx, scope, actor, riskID)
	if err != nil {
		return nil, err
	}
	if !r.CanMove {
		return nil, thunderdome.ErrRiskForbidden
	}

	rows, err := s.DB.QueryContext(ctx,
		places()+` AND ($3 OR pl.admin) AND ($4 OR pl.kind <> 'project')
		ORDER BY array_position(ARRAY['organization', 'department', 'team', 'project'], pl.kind), lower(pl.name), pl.id`,
		r.Source.ID, actor.UserID, actor.Global, projects)
	if err != nil {
		return nil, fmt.Errorf("list risk move targets error: %w", err)
	}
	defer rows.Close()

	targets := make([]*thunderdome.RiskSource, 0)
	for rows.Next() {
		t := &thunderdome.RiskSource{}
		var admin bool
		if err := rows.Scan(&t.Kind, &t.ID, &t.Name, &t.OrganizationID, &t.DepartmentID, &admin); err != nil {
			return nil, fmt.Errorf("scan risk move target error: %w", err)
		}
		targets = append(targets, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risk move targets error: %w", err)
	}
	if err := s.countRemovedLinks(ctx, riskID, targets); err != nil {
		return nil, err
	}
	if err := s.countRemovedLabels(ctx, riskID, targets); err != nil {
		return nil, err
	}
	if err := s.countRemovedInitiatives(ctx, riskID, targets); err != nil {
		return nil, err
	}

	return targets, nil
}

// MoveRisk moves a risk within its organization, for an actor who administers both ends. An owner who may not own it
// where it goes is cleared.
func (s *Service) MoveRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, target thunderdome.RiskScope) error {
	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanMove {
			return thunderdome.ErrRiskForbidden
		}
		column, targetID, err := scopeColumn(target)
		if err != nil {
			return thunderdome.ErrRiskMoveInvalid
		}
		kind, _ := kindOf(target)

		var admin bool
		err = tx.QueryRowContext(ctx,
			`SELECT admin FROM (`+places()+`) found WHERE kind = $3 AND id = $4`,
			r.Source.ID, actor.UserID, kind, targetID,
		).Scan(&admin)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrRiskMoveInvalid
		}
		if err != nil {
			return fmt.Errorf("check risk move target error: %w", err)
		}
		if !admin && !actor.Global {
			return thunderdome.ErrRiskForbidden
		}

		result, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.risk SET organization_id = NULLIF($1, '')::uuid, department_id = NULLIF($2, '')::uuid,
				team_id = NULLIF($3, '')::uuid, project_id = NULLIF($4, '')::uuid, updated_at = NOW()
			WHERE id = $5 AND (SELECT COUNT(*) FROM thunderdome.risk WHERE `+column+` = $6) < $7`,
			scopeArgs(target, r.ID, targetID, thunderdome.RisksMax)...)
		if err != nil {
			return fmt.Errorf("move risk error: %w", err)
		}
		moved, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("move risk rows affected error: %w", err)
		}
		if moved == 0 {
			return thunderdome.ErrRiskLimitReached
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.risk r SET owner_id = NULL, review_reminded_for = NULL
			WHERE r.id = $1 AND r.owner_id IS NOT NULL AND NOT `+eligible("r.owner_id"), r.ID,
		); err != nil {
			return fmt.Errorf("clear risk owner error: %w", err)
		}
		if err := removeDisallowedLinks(ctx, tx, r.ID, column, targetID); err != nil {
			return err
		}
		if err := removeDisallowedLabels(ctx, tx, r.ID); err != nil {
			return err
		}
		if err := removeDisallowedInitiatives(ctx, tx, r.ID); err != nil {
			return err
		}

		return nil
	})
}

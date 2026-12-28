// Package risk stores the risk registers of projects, teams, departments and organizations.
package risk

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service is the PostgreSQL implementation of the risk data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
	// ProjectsOff is whether the instance has Projects turned off
	ProjectsOff bool
	// Storage keeps the files attached to risks
	Storage *storage.Store
}

// querier is what a query is run on, the database or a transaction
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// standing is the actor as they are in the scope now: an archived project is read only, so no one writes there
func (s *Service) standing(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
) (thunderdome.RiskActor, error) {
	if scope.ProjectID == "" {
		return actor, nil
	}
	var archived bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project WHERE id = $1 AND archived_at IS NOT NULL)`, scope.ProjectID,
	).Scan(&archived); err != nil {
		return actor, fmt.Errorf("check risk project error: %w", err)
	}
	if archived {
		actor.Writer = false
	}

	return actor, nil
}

// scopeColumn is the risk column holding what registers it, and its ID
func scopeColumn(scope thunderdome.RiskScope) (string, string, error) {
	switch {
	case scope.ProjectID != "":
		return "project_id", scope.ProjectID, nil
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrRiskNotFound
}

// selectRisks selects risks, to be narrowed by conditions on `r`
func selectRisks() string {
	return `SELECT r.id, COALESCE(r.organization_id::text, ''), COALESCE(r.department_id::text, ''),
		COALESCE(r.team_id::text, ''), COALESCE(r.project_id::text, ''), r.title, r.description, r.likelihood,
		r.impact, r.response, r.mitigation_plan, COALESCE(r.owner_id::text, ''), COALESCE(ow.name, ''),
		r.owner_id IS NOT NULL AND ` + eligible("r.owner_id") + `,
		COALESCE(to_char(r.review_date, 'YYYY-MM-DD'), ''), r.closed_at, COALESCE(cb.name, ''),
		COALESCE(r.created_by::text, ''), r.created_at, r.updated_at,
		COALESCE(o.name, d.name, t.name, p.name, ''),
		COALESCE(d.organization_id::text, t.organization_id::text, td.organization_id::text, ''),
		COALESCE(t.department_id::text, '')
	FROM thunderdome.risk r
	LEFT JOIN thunderdome.organization o ON o.id = r.organization_id
	LEFT JOIN thunderdome.organization_department d ON d.id = r.department_id
	LEFT JOIN thunderdome.team t ON t.id = r.team_id
	LEFT JOIN thunderdome.organization_department td ON td.id = t.department_id
	LEFT JOIN thunderdome.project p ON p.id = r.project_id
	LEFT JOIN thunderdome.users ow ON ow.id = r.owner_id
	LEFT JOIN thunderdome.users cb ON cb.id = r.closed_by`
}

// scanRisk reads a row of selectRisks, saying what the actor may do with it in the scope
func scanRisk(row interface{ Scan(dest ...any) error }, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
) (*thunderdome.Risk, error) {
	r := &thunderdome.Risk{}
	var closedAt sql.NullTime
	if err := row.Scan(&r.ID, &r.OrganizationID, &r.DepartmentID, &r.TeamID, &r.ProjectID, &r.Title,
		&r.Description, &r.Likelihood, &r.Impact, &r.Response, &r.MitigationPlan, &r.OwnerID, &r.OwnerName,
		&r.OwnerHasAccess, &r.ReviewDate, &closedAt, &r.ClosedByName, &r.CreatedBy, &r.CreatedAt, &r.UpdatedAt,
		&r.Source.Name, &r.Source.OrganizationID, &r.Source.DepartmentID,
	); err != nil {
		return nil, err
	}
	if closedAt.Valid {
		r.ClosedAt = &closedAt.Time
	}
	r.Score = r.Likelihood * r.Impact
	r.Band = thunderdome.RiskBand(r.Likelihood, r.Impact)
	registered := thunderdome.RiskScope{
		OrganizationID: r.OrganizationID, DepartmentID: r.DepartmentID, TeamID: r.TeamID, ProjectID: r.ProjectID,
	}
	r.Source.Kind, r.Source.ID = kindOf(registered)
	r.RolledUp = registered != scope
	// what rolls up is only changed where it is registered
	if r.RolledUp {
		return r, nil
	}
	r.CanReopen = actor.MayManage(scope)
	r.CanEdit = r.CanReopen || (actor.Writer && r.OwnerID == actor.UserID)
	r.CanDelete = actor.Writer && (actor.Admin || r.CreatedBy == actor.UserID)
	r.CanMove = actor.Writer && actor.Admin

	return r, nil
}

// ListRisks gets the risks of a scope and of what is below it that the actor can read, highest score first
func (s *Service) ListRisks(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	filter thunderdome.RiskFilter) (*thunderdome.RiskList, error) {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		selectRisks()+` WHERE (r.`+column+` = $1`+rolledUp(column)+`)
			AND ($2 = 'all' OR (r.closed_at IS NOT NULL) = ($2 = 'closed'))
		ORDER BY r.likelihood * r.impact DESC, r.impact DESC, r.created_at, r.id`,
		rollUpArgs(column, scopeID, actor, filter)...)
	if err != nil {
		return nil, fmt.Errorf("list risks error: %w", err)
	}
	defer rows.Close()

	list := &thunderdome.RiskList{
		Risks: make([]*thunderdome.Risk, 0), CanAdd: actor.MayManage(scope), CanManageLabels: actor.Writer && actor.Admin,
	}
	for rows.Next() {
		r, err := scanRisk(rows, scope, actor)
		if err != nil {
			return nil, fmt.Errorf("scan risk error: %w", err)
		}
		list.Risks = append(list.Risks, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list risks error: %w", err)
	}
	rows.Close()
	if err := s.addLabels(ctx, list.Risks...); err != nil {
		return nil, err
	}
	if err := s.markWatched(ctx, actor.UserID, list.Risks...); err != nil {
		return nil, err
	}

	return list, nil
}

// GetRisk gets one of a scope's risks
func (s *Service) GetRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) (*thunderdome.Risk, error) {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return nil, err
	}
	r, err := scanRisk(s.DB.QueryRowContext(ctx,
		selectRisks()+` WHERE r.`+column+` = $1 AND r.id = $2`, scopeID, riskID), scope, actor)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRiskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get risk error: %w", err)
	}
	if err := s.addLabels(ctx, r); err != nil {
		return nil, err
	}
	if err := s.markWatched(ctx, actor.UserID, r); err != nil {
		return nil, err
	}

	return r, nil
}

// CreateRisk registers a risk, for an actor who may add to the scope
func (s *Service) CreateRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	input thunderdome.RiskInput) (*thunderdome.Risk, error) {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return nil, err
	}
	if !actor.MayManage(scope) {
		return nil, thunderdome.ErrRiskForbidden
	}
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	if input.OwnerID != "" {
		if _, err := uuid.Parse(input.OwnerID); err != nil {
			return nil, thunderdome.ErrRiskOwnerInvalid
		}
		if err := requireOwner(ctx, s.DB, scope, input.OwnerID); err != nil {
			return nil, err
		}
	}

	retroID, storyboardID, itemID, err := s.createOrigin(ctx, actor.UserID, input.Origin)
	if err != nil {
		return nil, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create risk begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var id string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.risk (`+column+`, title, description, likelihood, impact, response,
			mitigation_plan, owner_id, review_date, created_by, origin_retro_id, origin_storyboard_id, origin_item_id)
		SELECT $1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid, NULLIF($9, '')::date, $10,
			NULLIF($12, '')::uuid, NULLIF($13, '')::uuid, NULLIF($14, '')::uuid
		WHERE (SELECT COUNT(*) FROM thunderdome.risk WHERE `+column+` = $1) < $11
		RETURNING id`,
		scopeID, input.Title, input.Description, input.Likelihood, input.Impact, input.Response, input.MitigationPlan,
		input.OwnerID, input.ReviewDate, actor.UserID, thunderdome.RisksMax, retroID, storyboardID, itemID,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrRiskLimitReached
	}
	if err != nil {
		return nil, fmt.Errorf("create risk error: %w", err)
	}
	if len(input.LabelIDs) > 0 {
		if err := setLabels(ctx, tx, scope, id, input.LabelIDs); err != nil {
			return nil, err
		}
	}
	if err := recordRating(ctx, tx, id, actor.UserID); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create risk commit error: %w", err)
	}
	s.tellOwner(ctx, id, actor.UserID, input.OwnerID)

	return s.GetRisk(ctx, scope, actor, id)
}

// change runs a change to a risk of the scope in a transaction, holding the risk as it is found
func (s *Service) change(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor, riskID string,
	apply func(tx *sql.Tx, r *thunderdome.Risk) error) error {
	column, scopeID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	if actor, err = s.standing(ctx, scope, actor); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change risk begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	r, err := scanRisk(tx.QueryRowContext(ctx,
		selectRisks()+` WHERE r.`+column+` = $1 AND r.id = $2 FOR UPDATE OF r`, scopeID, riskID), scope, actor)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrRiskNotFound
	}
	if err != nil {
		return fmt.Errorf("change risk error: %w", err)
	}
	if err := apply(tx, r); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("change risk commit error: %w", err)
	}

	return nil
}

// UpdateRisk saves what is written about a risk. Its owner is only checked when it changes, so that a risk whose owner
// has left can still be edited.
func (s *Service) UpdateRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, input thunderdome.RiskInput) (*thunderdome.Risk, error) {
	if err := input.Normalize(); err != nil {
		return nil, err
	}
	var newOwner string
	var rated bool
	err := s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanEdit {
			return thunderdome.ErrRiskForbidden
		}
		if input.OwnerID != "" && input.OwnerID != r.OwnerID {
			newOwner = input.OwnerID
			if _, err := uuid.Parse(input.OwnerID); err != nil {
				return thunderdome.ErrRiskOwnerInvalid
			}
			if err := requireOwner(ctx, tx, scope, input.OwnerID); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.risk SET title = $2, description = $3, likelihood = $4, impact = $5, response = $6,
				mitigation_plan = $7, owner_id = NULLIF($8, '')::uuid, review_date = NULLIF($9, '')::date,
				-- another review date is reminded of again
				-- as is the same one for another owner
				review_reminded_for = CASE WHEN review_date IS NOT DISTINCT FROM NULLIF($9, '')::date
					AND owner_id IS NOT DISTINCT FROM NULLIF($8, '')::uuid THEN review_reminded_for END,
				updated_at = NOW()
			WHERE id = $1`,
			r.ID, input.Title, input.Description, input.Likelihood, input.Impact, input.Response, input.MitigationPlan,
			input.OwnerID, input.ReviewDate,
		); err != nil {
			return fmt.Errorf("update risk error: %w", err)
		}
		if input.LabelIDs != nil {
			if err := setLabels(ctx, tx, scope, r.ID, input.LabelIDs); err != nil {
				return err
			}
		}
		rated = input.Likelihood != r.Likelihood || input.Impact != r.Impact
		if rated {
			return recordRating(ctx, tx, r.ID, actor.UserID)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	s.tellOwner(ctx, riskID, actor.UserID, newOwner)
	if rated {
		s.tellWatchers(ctx, thunderdome.NotificationTypeRiskRated, riskID, actor.UserID)
	}

	return s.GetRisk(ctx, scope, actor, riskID)
}

// SetRiskClosed closes a risk, recording when and by whom, or reopens it
func (s *Service) SetRiskClosed(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string, closed bool) (*thunderdome.Risk, error) {
	var changed bool
	err := s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if (closed && !r.CanEdit) || (!closed && !r.CanReopen) {
			return thunderdome.ErrRiskForbidden
		}
		// closing what is closed keeps who first did
		if closed == (r.ClosedAt != nil) {
			return nil
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.risk SET closed_at = CASE WHEN $2 THEN NOW() END,
				closed_by = CASE WHEN $2 THEN $3::uuid END, updated_at = NOW()
			WHERE id = $1`, r.ID, closed, actor.UserID,
		); err != nil {
			return fmt.Errorf("close risk error: %w", err)
		}
		changed = true

		return nil
	})
	if err != nil {
		return nil, err
	}
	if changed {
		kind := thunderdome.NotificationTypeRiskReopened
		if closed {
			kind = thunderdome.NotificationTypeRiskClosed
		}
		s.tellWatchers(ctx, kind, riskID, actor.UserID)
	}

	return s.GetRisk(ctx, scope, actor, riskID)
}

// DeleteRisk removes a risk, for an admin of the scope or who registered it
func (s *Service) DeleteRisk(ctx context.Context, scope thunderdome.RiskScope, actor thunderdome.RiskActor,
	riskID string) error {
	return s.change(ctx, scope, actor, riskID, func(tx *sql.Tx, r *thunderdome.Risk) error {
		if !r.CanDelete {
			return thunderdome.ErrRiskForbidden
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM thunderdome.risk WHERE id = $1`, r.ID); err != nil {
			return fmt.Errorf("delete risk error: %w", err)
		}

		return nil
	})
}

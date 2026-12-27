package diagram

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// requireVersion confirms the owner's diagram has the published version
func (s *Service) requireVersion(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.diagram_version v
			JOIN thunderdome.diagram d ON d.id = v.diagram_id
			WHERE d.`+column+` = $1 AND v.diagram_id = $2 AND v.version = $3)`,
		ownerID, diagramID, version,
	).Scan(&found); err != nil {
		return fmt.Errorf("find diagram version error: %w", err)
	}
	if !found {
		return thunderdome.ErrDiagramVersionNotFound
	}

	return nil
}

// GetDiagramApproval gets the sign off of a version of an owner's diagram
func (s *Service) GetDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	version int) (*thunderdome.DiagramApproval, error) {
	if err := s.requireVersion(ctx, scope, diagramID, version); err != nil {
		return nil, err
	}
	approval := &thunderdome.DiagramApproval{}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT approval_min FROM thunderdome.diagram_version WHERE diagram_id = $1 AND version = $2`,
		diagramID, version,
	).Scan(&approval.Min); err != nil {
		return nil, fmt.Errorf("get diagram approval rule error: %w", err)
	}
	approvers, err := s.listApprovers(ctx, diagramID, version)
	if err != nil {
		return nil, err
	}
	approval.Approvers = approvers

	return approval, nil
}

// SetDiagramApprovalRule sets how many of those asked must approve a version, 0 for all of them
func (s *Service) SetDiagramApprovalRule(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int,
	min int) error {
	if min < 0 || min > thunderdome.DiagramApproversMax {
		return thunderdome.ErrDiagramApprovalInvalid
	}
	if err := s.requireVersion(ctx, scope, diagramID, version); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.diagram_version SET approval_min = $3 WHERE diagram_id = $1 AND version = $2`,
		diagramID, version, min,
	); err != nil {
		return fmt.Errorf("set diagram approval rule error: %w", err)
	}

	return nil
}

func (s *Service) listApprovers(ctx context.Context, diagramID string,
	version int) ([]*thunderdome.DiagramApprover, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT a.user_id, COALESCE(u.name, ''), a.decision, a.note, a.decided_at
		FROM thunderdome.diagram_version_approver a
		JOIN thunderdome.users u ON u.id = a.user_id
		WHERE a.diagram_id = $1 AND a.version = $2 ORDER BY lower(u.name), a.user_id`, diagramID, version)
	if err != nil {
		return nil, fmt.Errorf("list diagram approvers error: %w", err)
	}
	defer rows.Close()

	approvers := make([]*thunderdome.DiagramApprover, 0)
	for rows.Next() {
		a := &thunderdome.DiagramApprover{}
		if err := rows.Scan(&a.UserID, &a.Name, &a.Decision, &a.Note, &a.DecidedAt); err != nil {
			return nil, fmt.Errorf("scan diagram approver error: %w", err)
		}
		approvers = append(approvers, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram approvers error: %w", err)
	}

	return approvers, nil
}

// approvalStatuses gives where the sign off of each version of a diagram stands, those with no approvers left out
func (s *Service) approvalStatuses(ctx context.Context, diagramID string) (map[int]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		// a number needed is no more than those there are to give it
		`SELECT a.version, CASE
			WHEN bool_or(a.decision = 'changes_requested') THEN 'changes_requested'
			WHEN COUNT(*) FILTER (WHERE a.decision = 'approved')
				>= COALESCE(LEAST(NULLIF(v.approval_min, 0), COUNT(*)), COUNT(*)) THEN 'approved'
			ELSE 'in_review' END
		FROM thunderdome.diagram_version_approver a
		JOIN thunderdome.diagram_version v ON v.diagram_id = a.diagram_id AND v.version = a.version
		WHERE a.diagram_id = $1 GROUP BY a.version, v.approval_min`, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram approval statuses error: %w", err)
	}
	defer rows.Close()

	statuses := make(map[int]string)
	for rows.Next() {
		var version int
		var status string
		if err := rows.Scan(&version, &status); err != nil {
			return nil, fmt.Errorf("scan diagram approval status error: %w", err)
		}
		statuses[version] = status
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram approval statuses error: %w", err)
	}

	return statuses, nil
}

// RequestDiagramApproval asks people to approve a version, and asks again those listed who haven't decided. Each must
// be able to see the owner and not be a guest, disabled or the one asking.
func (s *Service) RequestDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	version int, approverIDs []string) error {
	approverIDs = slices.Compact(slices.Sorted(slices.Values(approverIDs)))
	if len(approverIDs) == 0 || len(approverIDs) > thunderdome.DiagramApproversMax ||
		slices.Contains(approverIDs, userID) {
		return thunderdome.ErrDiagramApprovalInvalid
	}
	if err := s.requireVersion(ctx, scope, diagramID, version); err != nil {
		return err
	}
	var able int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.users u JOIN thunderdome.diagram r ON r.id = $1
		WHERE u.id = ANY($2::text[]::uuid[]) AND u.type <> 'GUEST' AND u.disabled IS NOT TRUE
			AND `+notification.OwnerReader("u.id"), diagramID, approverIDs,
	).Scan(&able); err != nil {
		return fmt.Errorf("check diagram approvers error: %w", err)
	}
	if able != len(approverIDs) {
		return thunderdome.ErrDiagramApprovalInvalid
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("request diagram approval error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// holds others asking at once, so that the limit holds
	if _, err := lock(ctx, tx, scope, diagramID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_version_approver (diagram_id, version, user_id, requested_by)
		SELECT $1, $2, u, $4 FROM unnest($3::text[]::uuid[]) AS u
		ON CONFLICT (diagram_id, version, user_id) DO UPDATE SET requested_by = EXCLUDED.requested_by
		WHERE diagram_version_approver.decision = ''`,
		diagramID, version, approverIDs, userID,
	); err != nil {
		return fmt.Errorf("add diagram approvers error: %w", err)
	}
	var total int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.diagram_version_approver WHERE diagram_id = $1 AND version = $2`,
		diagramID, version,
	).Scan(&total); err != nil {
		return fmt.Errorf("count diagram approvers error: %w", err)
	}
	if total > thunderdome.DiagramApproversMax {
		return thunderdome.ErrDiagramApprovalInvalid
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("request diagram approval error: %w", err)
	}

	asked, err := s.listApprovers(ctx, diagramID, version)
	if err != nil {
		s.Logger.Ctx(ctx).Error("find asked diagram approvers error", zap.Error(err), zap.String("diagram_id", diagramID))
		return nil
	}
	var tell []string
	for _, approver := range asked {
		if approver.Decision == "" && slices.Contains(approverIDs, approver.UserID) {
			tell = append(tell, approver.UserID)
		}
	}
	s.tellApproval(ctx, thunderdome.NotificationTypeDiagramApprovalRequested, diagramID, userID, "", version, tell)

	return nil
}

// DecideDiagramApproval records what an approver decided on a version, and tells the one who asked. They can change
// their mind.
func (s *Service) DecideDiagramApproval(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	version int, decision string, note string) error {
	note, err := thunderdome.NormalizeDiagramDecision(decision, note)
	if err != nil {
		return err
	}
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	var requestedBy sql.NullString
	err = s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.diagram_version_approver a SET decision = $5, note = $6, decided_at = NOW()
		FROM thunderdome.diagram d
		LEFT JOIN thunderdome.project ON project.id = d.project_id
		WHERE a.diagram_id = d.id AND d.`+column+` = $1 AND d.id = $2 AND a.user_id = $3 AND a.version = $4
			AND `+project.Active+`
		RETURNING a.requested_by`,
		ownerID, diagramID, userID, version, decision, note,
	).Scan(&requestedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrDiagramApproverNotFound
	}
	if err != nil {
		return fmt.Errorf("decide diagram approval error: %w", err)
	}

	if requestedBy.Valid {
		kind := thunderdome.NotificationTypeDiagramApproved
		if decision == thunderdome.DiagramRequestChanges {
			kind = thunderdome.NotificationTypeDiagramChangesRequested
		}
		// each who decides keeps their own notice
		s.tellApproval(ctx, kind, diagramID, userID, userID, version, []string{requestedBy.String})
	}

	return nil
}

// RemoveDiagramApprover takes back the asking of a person. Only an admin can remove one who has decided, so that an
// objection isn't quietly dropped.
func (s *Service) RemoveDiagramApprover(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, version int,
	approverID string, isAdmin bool) error {
	if err := s.requireVersion(ctx, scope, diagramID, version); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_version_approver
		WHERE diagram_id = $1 AND version = $2 AND user_id = $3 AND ($4::boolean OR decision = '')`,
		diagramID, version, approverID, isAdmin)
	if err != nil {
		return fmt.Errorf("remove diagram approver error: %w", err)
	}
	if removed, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("remove diagram approver error: %w", err)
	} else if removed > 0 {
		return nil
	}

	var decided bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.diagram_version_approver
			WHERE diagram_id = $1 AND version = $2 AND user_id = $3)`, diagramID, version, approverID,
	).Scan(&decided); err != nil {
		return fmt.Errorf("find diagram approver error: %w", err)
	}
	if decided {
		return thunderdome.ErrDiagramApprovalForbidden
	}

	return thunderdome.ErrDiagramApproverNotFound
}

// tellApproval notifies people of the sign off of a version. It is saved by then, so a failure is logged.
func (s *Service) tellApproval(ctx context.Context, kind string, diagramID string, actorID string, targetID string,
	version int, userIDs []string) {
	ctx = context.WithoutCancel(ctx)
	if err := notification.Notify(ctx, s.DB, notification.Notice{
		Type:        kind,
		ReferenceID: diagramID,
		TargetID:    targetID,
		ActorID:     actorID,
		Data:        map[string]string{"version": strconv.Itoa(version)},
	}, userIDs); err != nil {
		s.Logger.Ctx(ctx).Error("notify diagram approval error", zap.Error(err), zap.String("diagram_id", diagramID))
	}
}

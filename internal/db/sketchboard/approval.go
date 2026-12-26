package sketchboard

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

// requireVersion confirms the owner's board has the published version
func (s *Service) requireVersion(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1`+versionFrom+column+` = $1 AND s.id = $2 AND v.version = $3)`,
		ownerID, id, version,
	).Scan(&found); err != nil {
		return fmt.Errorf("find sketchboard version error: %w", err)
	}
	if !found {
		return thunderdome.ErrSketchboardVersionNotFound
	}

	return nil
}

// GetSketchboardApproval gets the sign off of a version of a board
func (s *Service) GetSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	version int,
) (*thunderdome.SketchboardApproval, error) {
	if err := s.requireVersion(ctx, scope, id, version); err != nil {
		return nil, err
	}
	approval := &thunderdome.SketchboardApproval{}
	if err := s.DB.QueryRowContext(ctx,
		`SELECT approval_min FROM thunderdome.sketchboard_version WHERE sketchboard_id = $1 AND version = $2`,
		id, version,
	).Scan(&approval.Min); err != nil {
		return nil, fmt.Errorf("get sketchboard approval rule error: %w", err)
	}
	approvers, err := s.listApprovers(ctx, id, version)
	if err != nil {
		return nil, err
	}
	approval.Approvers = approvers

	return approval, nil
}

// SetSketchboardApprovalRule sets how many of those asked must approve a version, 0 for all of them
func (s *Service) SetSketchboardApprovalRule(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	version int, min int,
) error {
	if min < 0 || min > thunderdome.SketchboardApproversMax {
		return thunderdome.ErrSketchboardApprovalInvalid
	}
	if err := s.requireVersion(ctx, scope, id, version); err != nil {
		return err
	}
	if _, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard_version SET approval_min = $3 WHERE sketchboard_id = $1 AND version = $2`,
		id, version, min,
	); err != nil {
		return fmt.Errorf("set sketchboard approval rule error: %w", err)
	}

	return nil
}

func (s *Service) listApprovers(ctx context.Context, id string, version int,
) ([]*thunderdome.SketchboardApprover, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT a.user_id, COALESCE(u.name, ''), a.decision, a.note, a.decided_at
		FROM thunderdome.sketchboard_version_approver a
		JOIN thunderdome.users u ON u.id = a.user_id
		WHERE a.sketchboard_id = $1 AND a.version = $2 ORDER BY lower(u.name), a.user_id`, id, version)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard approvers error: %w", err)
	}
	defer rows.Close()

	approvers := make([]*thunderdome.SketchboardApprover, 0)
	for rows.Next() {
		a := &thunderdome.SketchboardApprover{}
		if err := rows.Scan(&a.UserID, &a.Name, &a.Decision, &a.Note, &a.DecidedAt); err != nil {
			return nil, fmt.Errorf("scan sketchboard approver error: %w", err)
		}
		approvers = append(approvers, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard approvers error: %w", err)
	}

	return approvers, nil
}

// approvalStatuses gives where the sign off of each version of a board stands, those with no approvers left out
func (s *Service) approvalStatuses(ctx context.Context, id string) (map[int]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		// a number needed is no more than those there are to give it
		`SELECT a.version, CASE
			WHEN bool_or(a.decision = 'changes_requested') THEN 'changes_requested'
			WHEN COUNT(*) FILTER (WHERE a.decision = 'approved')
				>= COALESCE(LEAST(NULLIF(v.approval_min, 0), COUNT(*)), COUNT(*)) THEN 'approved'
			ELSE 'in_review' END
		FROM thunderdome.sketchboard_version_approver a
		JOIN thunderdome.sketchboard_version v ON v.sketchboard_id = a.sketchboard_id AND v.version = a.version
		WHERE a.sketchboard_id = $1 GROUP BY a.version, v.approval_min`, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard approval statuses error: %w", err)
	}
	defer rows.Close()

	statuses := make(map[int]string)
	for rows.Next() {
		var version int
		var status string
		if err := rows.Scan(&version, &status); err != nil {
			return nil, fmt.Errorf("scan sketchboard approval status error: %w", err)
		}
		statuses[version] = status
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard approval statuses error: %w", err)
	}

	return statuses, nil
}

// RequestSketchboardApproval asks people to approve a version, and asks again those listed who haven't decided. Each
// must be able to open the board and not be a guest, disabled or the one asking.
func (s *Service) RequestSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, version int, approverIDs []string,
) error {
	approverIDs = slices.Compact(slices.Sorted(slices.Values(approverIDs)))
	if len(approverIDs) == 0 || len(approverIDs) > thunderdome.SketchboardApproversMax ||
		slices.Contains(approverIDs, userID) {
		return thunderdome.ErrSketchboardApprovalInvalid
	}
	if err := s.requireVersion(ctx, scope, id, version); err != nil {
		return err
	}
	var able int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.users u JOIN thunderdome.sketchboard r ON r.id = $1
		WHERE u.id = ANY($2::text[]::uuid[]) AND u.type <> 'GUEST' AND u.disabled IS NOT TRUE
			AND (u.type = 'ADMIN' OR `+notification.OwnerReader("u.id")+`)`, id, approverIDs,
	).Scan(&able); err != nil {
		return fmt.Errorf("check sketchboard approvers error: %w", err)
	}
	if able != len(approverIDs) {
		return thunderdome.ErrSketchboardApprovalInvalid
	}

	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("request sketchboard approval error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	// holds others asking at once, so that the limit holds
	if _, _, err := held(ctx, tx, column, ownerID, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.sketchboard_version_approver (sketchboard_id, version, user_id, requested_by)
		SELECT $1, $2, u, $4 FROM unnest($3::text[]::uuid[]) AS u
		ON CONFLICT (sketchboard_id, version, user_id) DO UPDATE SET requested_by = EXCLUDED.requested_by
		WHERE sketchboard_version_approver.decision = ''`,
		id, version, approverIDs, userID,
	); err != nil {
		return fmt.Errorf("add sketchboard approvers error: %w", err)
	}
	var total int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.sketchboard_version_approver WHERE sketchboard_id = $1 AND version = $2`,
		id, version,
	).Scan(&total); err != nil {
		return fmt.Errorf("count sketchboard approvers error: %w", err)
	}
	if total > thunderdome.SketchboardApproversMax {
		return thunderdome.ErrSketchboardApprovalInvalid
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("request sketchboard approval error: %w", err)
	}

	asked, err := s.listApprovers(ctx, id, version)
	if err != nil {
		s.Logger.Ctx(ctx).Error("find asked sketchboard approvers error", zap.Error(err), zap.String("sketchboard_id", id))
		return nil
	}
	var tell []string
	for _, approver := range asked {
		if approver.Decision == "" && slices.Contains(approverIDs, approver.UserID) {
			tell = append(tell, approver.UserID)
		}
	}
	s.tellApproval(ctx, thunderdome.NotificationTypeSketchboardApprovalRequested, id, userID, "", version, tell)

	return nil
}

// DecideSketchboardApproval records what an approver decided on a version, and tells the one who asked. They can change
// their mind.
func (s *Service) DecideSketchboardApproval(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, version int, decision string, note string,
) error {
	note, err := thunderdome.NormalizeSketchboardDecision(decision, note)
	if err != nil {
		return err
	}
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	var requestedBy sql.NullString
	err = s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.sketchboard_version_approver a SET decision = $5, note = $6, decided_at = NOW()
		FROM thunderdome.sketchboard s
		WHERE a.sketchboard_id = s.id AND s.`+column+` = $1 AND s.id = $2 AND a.user_id = $3 AND a.version = $4
			AND (s.project_id IS NULL OR EXISTS (SELECT 1 FROM thunderdome.project
				WHERE project.id = s.project_id AND `+project.Active+`))
		RETURNING a.requested_by`,
		ownerID, id, userID, version, decision, note,
	).Scan(&requestedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrSketchboardApproverNotFound
	}
	if err != nil {
		return fmt.Errorf("decide sketchboard approval error: %w", err)
	}

	if requestedBy.Valid {
		kind := thunderdome.NotificationTypeSketchboardApproved
		if decision == thunderdome.SketchboardRequestChanges {
			kind = thunderdome.NotificationTypeSketchboardChangesRequested
		}
		// each who decides keeps their own notice
		s.tellApproval(ctx, kind, id, userID, userID, version, []string{requestedBy.String})
	}

	return nil
}

// RemoveSketchboardApprover takes back the asking of a person. Only an admin can remove one who has decided, so that an
// objection isn't quietly dropped.
func (s *Service) RemoveSketchboardApprover(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	version int, approverID string, isAdmin bool,
) error {
	if err := s.requireVersion(ctx, scope, id, version); err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard_version_approver
		WHERE sketchboard_id = $1 AND version = $2 AND user_id = $3 AND ($4::boolean OR decision = '')`,
		id, version, approverID, isAdmin)
	if err != nil {
		return fmt.Errorf("remove sketchboard approver error: %w", err)
	}
	if removed, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("remove sketchboard approver error: %w", err)
	} else if removed > 0 {
		return nil
	}

	var decided bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.sketchboard_version_approver
			WHERE sketchboard_id = $1 AND version = $2 AND user_id = $3)`, id, version, approverID,
	).Scan(&decided); err != nil {
		return fmt.Errorf("find sketchboard approver error: %w", err)
	}
	if decided {
		return thunderdome.ErrSketchboardApprovalForbidden
	}

	return thunderdome.ErrSketchboardApproverNotFound
}

// tellApproval notifies people of the sign off of a version. It is saved by then, so a failure is logged.
func (s *Service) tellApproval(ctx context.Context, kind string, id string, actorID string, targetID string,
	version int, userIDs []string,
) {
	ctx = context.WithoutCancel(ctx)
	if err := notification.Notify(ctx, s.DB, notification.Notice{
		Type:        kind,
		ReferenceID: id,
		TargetID:    targetID,
		ActorID:     actorID,
		Data:        map[string]string{"version": strconv.Itoa(version)},
	}, userIDs); err != nil {
		s.Logger.Ctx(ctx).Error("notify sketchboard approval error", zap.Error(err), zap.String("sketchboard_id", id))
	}
}

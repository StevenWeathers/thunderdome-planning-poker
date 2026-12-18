package objective

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// teamsIn is the teams of a user that are in an organization, both named by SQL expressions
func teamsIn(user string, org string) string {
	return `SELECT gt.id FROM thunderdome.team_user gu JOIN thunderdome.team gt ON gt.id = gu.team_id
		LEFT JOIN thunderdome.organization_department gd ON gd.id = gt.department_id
		WHERE gu.user_id = ` + user + ` AND COALESCE(gt.organization_id, gd.organization_id) = ` + org
}

// departmentsIn is the departments of a user that are in an organization
func departmentsIn(user string, org string) string {
	return `SELECT gd.id FROM thunderdome.department_user gu
		JOIN thunderdome.organization_department gd ON gd.id = gu.department_id
		WHERE gu.user_id = ` + user + ` AND gd.organization_id = ` + org
}

// goalsOn is true while the user keeps goals in the organization: a member of it, with goals turned off neither by it
// nor by a department or team of theirs in it
func goalsOn(user string, org string) string {
	hidden := func(table string, column string, owners string) string {
		return `NOT EXISTS (SELECT 1 FROM thunderdome.` + table + ` h WHERE h.feature = '` + thunderdome.ScopeFeatureGoals +
			`' AND h.` + column + ` IN (` + owners + `))`
	}

	return `(EXISTS (SELECT 1 FROM thunderdome.organization_user gm
			WHERE gm.organization_id = ` + org + ` AND gm.user_id = ` + user + `)
		AND ` + hidden("organization_hidden_feature", "organization_id", org) + `
		AND ` + hidden("department_hidden_feature", "department_id", departmentsIn(user, org)+
		` UNION SELECT gt.department_id FROM thunderdome.team gt WHERE gt.id IN (`+teamsIn(user, org)+`)`) + `
		AND ` + hidden("team_hidden_feature", "team_id", teamsIn(user, org)) + `)`
}

// goalReadable is true of the goal g that the user can see: their own, one of someone who reports to them, or one
// shared widely enough. Being an admin shows nothing.
func goalReadable(g string, user string) string {
	return `(` + goalsOn(g+".user_id", g+".organization_id") + `
		AND EXISTS (SELECT 1 FROM thunderdome.organization_user gv
			WHERE gv.organization_id = ` + g + `.organization_id AND gv.user_id = ` + user + `)
		AND (` + g + `.user_id = ` + user + `
			OR EXISTS (SELECT 1 FROM ` + db.FeedbackLinks + `
				WHERE l.organization_id = ` + g + `.organization_id AND l.user_id = ` + g + `.user_id
					AND l.lead_id = ` + user + ` AND l.role_kind = 'reporting' AND l.ended_at IS NULL)
			OR ` + g + `.visibility = '` + thunderdome.GoalVisibleToOrganization + `'
			OR (` + g + `.visibility = '` + thunderdome.GoalVisibleToTeam + `' AND EXISTS (
				SELECT 1 FROM thunderdome.team_user mine WHERE mine.user_id = ` + user + `
					AND mine.team_id IN (` + teamsIn(g+".user_id", g+".organization_id") + `)))))`
}

// objectiveShown is true of the objective o where objectives are on for it: in the organization, and in the
// department or team it belongs to
func objectiveShown(o string, org string) string {
	off := func(table string, column string, owner string) string {
		return `NOT EXISTS (SELECT 1 FROM thunderdome.` + table + ` oh WHERE oh.feature = '` +
			thunderdome.ScopeFeatureObjectives + `' AND oh.` + column + ` = ` + owner + `)`
	}
	department := `COALESCE(` + o + `.department_id,
		(SELECT department_id FROM thunderdome.team WHERE id = ` + o + `.team_id))`

	return `(` + off("organization_hidden_feature", "organization_id", org) + `
		AND ` + off("department_hidden_feature", "department_id", department) + `
		AND ` + off("team_hidden_feature", "team_id", o+".team_id") + `)`
}

// rollUp is true of the objective o that a goal of the user in the organization can roll up to: one of the
// organization, or of a department or team of theirs in it
func rollUp(o string, user string, org string) string {
	return `(` + objectiveShown(o, org) + `
		AND (` + o + `.organization_id = ` + org + `
			OR ` + o + `.department_id IN (` + departmentsIn(user, org) + `)
			OR ` + o + `.team_id IN (` + teamsIn(user, org) + `)))`
}

// goalSelect reads goals as the reader $1
func goalSelect() string {
	opens := `po.id IS NOT NULL AND ` + objectiveShown("po", "g.organization_id") + ` AND ` + readable("po", "$1")

	return `SELECT g.id, g.organization_id, g.user_id, COALESCE(u.name, ''), g.title, g.description,
		CASE WHEN ` + opens + ` THEN po.id::text ELSE '' END, CASE WHEN ` + opens + ` THEN po.title ELSE '' END,
		g.period_kind, to_char(g.period_start, 'YYYY-MM-DD'), to_char(g.period_end, 'YYYY-MM-DD'), g.status,
		g.status_note, g.visibility, g.user_id = $1::uuid AND EXISTS (SELECT 1 FROM thunderdome.organization_user gw
			WHERE gw.organization_id = g.organization_id AND gw.user_id = g.user_id AND gw.role <> 'VIEWER')
	FROM thunderdome.goal g
	JOIN thunderdome.users u ON u.id = g.user_id
	LEFT JOIN thunderdome.objective po ON po.id = g.objective_id`
}

func (s *Service) goals(ctx context.Context, q queryer, where string, args ...any) ([]*thunderdome.Goal, error) {
	rows, err := q.QueryContext(ctx, goalSelect()+` WHERE `+where+` ORDER BY g.period_start DESC, lower(g.title), g.id`,
		args...)
	if err != nil {
		return nil, fmt.Errorf("list goals error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.Goal, 0)
	ids := make([]string, 0)
	for rows.Next() {
		g := &thunderdome.Goal{}
		if err := rows.Scan(&g.ID, &g.OrganizationID, &g.UserID, &g.UserName, &g.Title, &g.Description, &g.ObjectiveID,
			&g.ObjectiveTitle, &g.PeriodKind, &g.PeriodStart, &g.PeriodEnd, &g.Status, &g.StatusNote, &g.Visibility,
			&g.CanEdit); err != nil {
			return nil, fmt.Errorf("scan goal error: %w", err)
		}
		found = append(found, g)
		ids = append(ids, g.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goals error: %w", err)
	}

	results, err := goalKeyResults(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	progress := make(map[string][]float64)
	for _, k := range results {
		progress[k.ObjectiveID] = append(progress[k.ObjectiveID], k.Progress)
	}
	for _, g := range found {
		g.Progress = thunderdome.ObjectiveProgress(progress[g.ID], nil)
	}

	return found, nil
}

// goalKeyResults lists what the goals are measured by, naming each one's goal as its objective
func goalKeyResults(ctx context.Context, q queryer, goalIDs []string) ([]*thunderdome.ObjectiveKeyResult, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, goal_id, title, unit, start_value, target_value, current_value, position
		FROM thunderdome.goal_key_result WHERE goal_id = ANY($1::text[]::uuid[]) ORDER BY position, id`, goalIDs)
	if err != nil {
		return nil, fmt.Errorf("list goal key results error: %w", err)
	}
	defer rows.Close()

	results := make([]*thunderdome.ObjectiveKeyResult, 0)
	for rows.Next() {
		k := &thunderdome.ObjectiveKeyResult{Source: thunderdome.KeyResultSourceManual}
		if err := rows.Scan(&k.ID, &k.ObjectiveID, &k.Title, &k.Unit, &k.StartValue, &k.TargetValue, &k.CurrentValue,
			&k.Position); err != nil {
			return nil, fmt.Errorf("scan goal key result error: %w", err)
		}
		k.Progress = thunderdome.KeyResultProgress(k.StartValue, k.TargetValue, k.CurrentValue)
		results = append(results, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goal key results error: %w", err)
	}

	return results, nil
}

// GoalOrganizations lists the organizations the user can keep goals in
func (s *Service) GoalOrganizations(ctx context.Context, userID string) ([]*thunderdome.GoalOrganization, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, COALESCE(o.name, ''), m.role <> 'VIEWER' FROM thunderdome.organization o
		JOIN thunderdome.organization_user m ON m.organization_id = o.id AND m.user_id = $1
		WHERE `+goalsOn("$1::uuid", "o.id")+` ORDER BY lower(o.name), o.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list goal organizations error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.GoalOrganization, 0)
	for rows.Next() {
		o := &thunderdome.GoalOrganization{}
		if err := rows.Scan(&o.ID, &o.Name, &o.CanWrite); err != nil {
			return nil, fmt.Errorf("scan goal organization error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goal organizations error: %w", err)
	}

	return found, nil
}

// Goals lists the goals of someone in the organization that the reader can see
func (s *Service) Goals(ctx context.Context, readerID string, orgID string, userID string,
) ([]*thunderdome.Goal, error) {
	return s.goals(ctx, s.DB, `g.organization_id = $2 AND g.user_id = $3 AND `+goalReadable("g", "$1::uuid"),
		readerID, orgID, userID)
}

func (s *Service) goal(ctx context.Context, q queryer, readerID string, orgID string, goalID string,
) (*thunderdome.Goal, error) {
	found, err := s.goals(ctx, q, `g.organization_id = $2 AND g.id = $3 AND `+goalReadable("g", "$1::uuid"),
		readerID, orgID, goalID)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, thunderdome.ErrGoalNotFound
	}

	return found[0], nil
}

// Goal gets a goal the reader can see, with its key results and check-ins
func (s *Service) Goal(ctx context.Context, readerID string, orgID string, goalID string,
) (*thunderdome.GoalDetail, error) {
	g, err := s.goal(ctx, s.DB, readerID, orgID, goalID)
	if err != nil {
		return nil, err
	}
	detail := &thunderdome.GoalDetail{Goal: *g}
	if detail.KeyResults, err = goalKeyResults(ctx, s.DB, []string{g.ID}); err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx, `SELECT id, status, note, progress, key_results::text, created_at
		FROM thunderdome.goal_update WHERE goal_id = $1 ORDER BY created_at DESC, id LIMIT `+
		fmt.Sprint(thunderdome.ObjectiveUpdatesLimit), g.ID)
	if err != nil {
		return nil, fmt.Errorf("list goal updates error: %w", err)
	}
	defer rows.Close()

	detail.Updates = make([]thunderdome.ObjectiveUpdate, 0)
	for rows.Next() {
		update := thunderdome.ObjectiveUpdate{UserID: g.UserID, UserName: g.UserName}
		var values string
		if err := rows.Scan(&update.ID, &update.Status, &update.Note, &update.Progress, &values,
			&update.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan goal update error: %w", err)
		}
		if err := json.Unmarshal([]byte(values), &update.KeyResults); err != nil {
			return nil, fmt.Errorf("decode goal update error: %w", err)
		}
		detail.Updates = append(detail.Updates, update)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goal updates error: %w", err)
	}

	return detail, nil
}

// checkRollUp refuses an objective a goal can't newly roll up to. mayLink is false where OKRs aren't available, which
// leaves only what it already rolls up to.
func checkRollUp(ctx context.Context, q queryer, userID string, orgID string, current string, objectiveID string,
	mayLink bool,
) error {
	if objectiveID == "" || objectiveID == current {
		return nil
	}
	if !mayLink || uuid.Validate(objectiveID) != nil {
		return thunderdome.ErrGoalRollUp
	}
	var found bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.objective o WHERE o.id = $1 AND `+
		rollUp("o", "$2::uuid", "$3::uuid")+`)`, objectiveID, userID, orgID).Scan(&found); err != nil {
		return fmt.Errorf("check goal roll up error: %w", err)
	}
	if !found {
		return thunderdome.ErrGoalRollUp
	}

	return nil
}

// GoalObjectives lists the objectives a goal of the user can roll up to
func (s *Service) GoalObjectives(ctx context.Context, userID string, orgID string,
) ([]*thunderdome.GoalObjective, error) {
	if err := keepsGoals(ctx, s.DB, userID, orgID); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id, o.title, COALESCE(t.name, d.name, org.name, ''),
			COALESCE(o.team_id::text, '')
		FROM `+objectiveFrom+` WHERE `+rollUp("o", "$1::uuid", "$2::uuid")+`
		ORDER BY o.period_start DESC, lower(o.title), o.id`, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("list goal objectives error: %w", err)
	}
	defer rows.Close()

	found := make([]*thunderdome.GoalObjective, 0)
	for rows.Next() {
		o := &thunderdome.GoalObjective{}
		if err := rows.Scan(&o.ID, &o.Title, &o.ScopeName, &o.TeamID); err != nil {
			return nil, fmt.Errorf("scan goal objective error: %w", err)
		}
		found = append(found, o)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list goal objectives error: %w", err)
	}

	return found, nil
}

// keepsGoals refuses someone who can't write goals in the organization: not a member of it, only looking on, or with
// goals turned off
func keepsGoals(ctx context.Context, q queryer, userID string, orgID string) error {
	var keeps bool
	if err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.organization_user
			WHERE organization_id = $2 AND user_id = $1 AND role <> 'VIEWER') AND `+goalsOn("$1::uuid", "$2::uuid"),
		userID, orgID).Scan(&keeps); err != nil {
		return fmt.Errorf("check goal keeper error: %w", err)
	}
	if !keeps {
		return thunderdome.ErrGoalUnavailable
	}

	return nil
}

// CreateGoal adds a goal of the user's own, returning its ID. The input must be normalized.
func (s *Service) CreateGoal(ctx context.Context, userID string, orgID string, input thunderdome.GoalInput,
	mayLink bool,
) (string, error) {
	if err := keepsGoals(ctx, s.DB, userID, orgID); err != nil {
		return "", err
	}
	var count int
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.goal WHERE user_id = $1
		AND organization_id = $2`, userID, orgID).Scan(&count); err != nil {
		return "", fmt.Errorf("count goals error: %w", err)
	}
	if count >= thunderdome.GoalMaximum {
		return "", thunderdome.ErrGoalFull
	}
	if err := checkRollUp(ctx, s.DB, userID, orgID, "", input.ObjectiveID, mayLink); err != nil {
		return "", err
	}

	var id string
	if err := s.DB.QueryRowContext(ctx, `INSERT INTO thunderdome.goal (organization_id, user_id, title, description,
			objective_id, period_kind, period_start, period_end, visibility)
		VALUES ($1, $2, $3, $4, NULLIF($5, '')::uuid, $6, $7::date, $8::date, $9) RETURNING id`,
		orgID, userID, input.Title, input.Description, input.ObjectiveID, input.PeriodKind, input.PeriodStart,
		input.PeriodEnd, input.Visibility).Scan(&id); err != nil {
		return "", fmt.Errorf("create goal error: %w", err)
	}

	return id, nil
}

// ownGoal locks a goal for its owner to change, returning what it rolls up to
func ownGoal(ctx context.Context, tx *sql.Tx, userID string, orgID string, goalID string) (string, error) {
	if err := keepsGoals(ctx, tx, userID, orgID); err != nil {
		return "", err
	}
	var current string
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(objective_id::text, '') FROM thunderdome.goal
		WHERE id = $1 AND organization_id = $2 AND user_id = $3 FOR UPDATE`, goalID, orgID, userID).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrGoalNotFound
	}
	if err != nil {
		return "", fmt.Errorf("lock goal error: %w", err)
	}

	return current, nil
}

// changeGoal runs a change its owner makes to a goal in a transaction
func (s *Service) changeGoal(ctx context.Context, userID string, orgID string, goalID string,
	change func(tx *sql.Tx, objectiveID string) error,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change goal begin error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	current, err := ownGoal(ctx, tx, userID, orgID, goalID)
	if err != nil {
		return err
	}
	if err := change(tx, current); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("change goal commit error: %w", err)
	}

	return nil
}

// UpdateGoal replaces what the user's goal says. The input must be normalized. An empty objective keeps one they can't
// open, which they weren't shown.
func (s *Service) UpdateGoal(ctx context.Context, userID string, orgID string, goalID string,
	input thunderdome.GoalInput, mayLink bool,
) error {
	return s.changeGoal(ctx, userID, orgID, goalID, func(tx *sql.Tx, current string) error {
		objectiveID := input.ObjectiveID
		if objectiveID == "" && current != "" {
			var shown bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM thunderdome.objective po
				WHERE po.id = $2 AND `+objectiveShown("po", "$3::uuid")+` AND `+readable("po", "$1")+`)`, userID, current,
				orgID).Scan(&shown); err != nil {
				return fmt.Errorf("check goal roll up error: %w", err)
			}
			if !shown {
				objectiveID = current
			}
		}
		if err := checkRollUp(ctx, tx, userID, orgID, current, objectiveID, mayLink); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE thunderdome.goal SET title = $2, description = $3,
				objective_id = NULLIF($4, '')::uuid, period_kind = $5, period_start = $6::date, period_end = $7::date,
				visibility = $8, updated_at = NOW()
			WHERE id = $1`, goalID, input.Title, input.Description, objectiveID, input.PeriodKind, input.PeriodStart,
			input.PeriodEnd, input.Visibility); err != nil {
			return fmt.Errorf("update goal error: %w", err)
		}

		return nil
	})
}

// DeleteGoal removes a goal of the user's, which they keep the right to with goals turned off
func (s *Service) DeleteGoal(ctx context.Context, userID string, orgID string, goalID string) error {
	result, err := s.DB.ExecContext(ctx, `DELETE FROM thunderdome.goal g WHERE g.id = $1 AND g.organization_id = $2
		AND g.user_id = $3 AND EXISTS (SELECT 1 FROM thunderdome.organization_user m
			WHERE m.organization_id = g.organization_id AND m.user_id = g.user_id AND m.role <> 'VIEWER')`,
		goalID, orgID, userID)
	if err != nil {
		return fmt.Errorf("delete goal error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrGoalNotFound, err)
	}

	return nil
}

// SaveGoalKeyResult adds a key result to the user's goal, or with an ID replaces one. Only those moved by hand are
// kept. The input must be normalized.
func (s *Service) SaveGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string, keyResultID string,
	input thunderdome.KeyResultInput,
) error {
	if input.Source != thunderdome.KeyResultSourceManual {
		return thunderdome.ErrGoalInvalid
	}

	return s.changeGoal(ctx, userID, orgID, goalID, func(tx *sql.Tx, _ string) error {
		if keyResultID == "" {
			var count int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM thunderdome.goal_key_result WHERE goal_id = $1`,
				goalID).Scan(&count); err != nil {
				return fmt.Errorf("count goal key results error: %w", err)
			}
			if count >= thunderdome.ObjectiveMaxKeyResults {
				return thunderdome.ErrGoalFull
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO thunderdome.goal_key_result (goal_id, title, unit,
					start_value, target_value, current_value, position)
				VALUES ($1, $2, $3, $4, $5, $6,
					(SELECT COALESCE(MAX(position), 0) + 1 FROM thunderdome.goal_key_result WHERE goal_id = $1))`,
				goalID, input.Title, input.Unit, input.StartValue, input.TargetValue, input.CurrentValue); err != nil {
				return fmt.Errorf("add goal key result error: %w", err)
			}

			return nil
		}

		return changedKeyResult(tx.ExecContext(ctx, `UPDATE thunderdome.goal_key_result SET title = $3, unit = $4,
				start_value = $5, target_value = $6, current_value = $7
			WHERE goal_id = $1 AND id = $2`, goalID, keyResultID, input.Title, input.Unit, input.StartValue,
			input.TargetValue, input.CurrentValue))
	})
}

func changedKeyResult(result sql.Result, err error) error {
	if err != nil {
		return fmt.Errorf("change goal key result error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrGoalNotFound, err)
	}

	return nil
}

// DeleteGoalKeyResult removes a key result of the user's goal
func (s *Service) DeleteGoalKeyResult(ctx context.Context, userID string, orgID string, goalID string,
	keyResultID string,
) error {
	return s.changeGoal(ctx, userID, orgID, goalID, func(tx *sql.Tx, _ string) error {
		return changedKeyResult(tx.ExecContext(ctx,
			`DELETE FROM thunderdome.goal_key_result WHERE goal_id = $1 AND id = $2`, goalID, keyResultID))
	})
}

// CheckInGoal records how the user's goal is going, with new values for its key results, and keeps the progress it
// came to. The check-in must be normalized.
func (s *Service) CheckInGoal(ctx context.Context, userID string, orgID string, goalID string,
	checkIn thunderdome.ObjectiveCheckIn,
) error {
	return s.changeGoal(ctx, userID, orgID, goalID, func(tx *sql.Tx, _ string) error {
		changed := make([]thunderdome.ObjectiveUpdateValue, 0, len(checkIn.Values))
		for _, value := range checkIn.Values {
			var title string
			err := tx.QueryRowContext(ctx, `UPDATE thunderdome.goal_key_result SET current_value = $3
				WHERE goal_id = $1 AND id::text = $2 RETURNING title`, goalID, value.KeyResultID, value.Value).Scan(&title)
			if errors.Is(err, sql.ErrNoRows) {
				return thunderdome.ErrGoalInvalid
			}
			if err != nil {
				return fmt.Errorf("check in to goal value error: %w", err)
			}
			changed = append(changed, thunderdome.ObjectiveUpdateValue{KeyResultID: value.KeyResultID, Title: title,
				Value: value.Value})
		}

		results, err := goalKeyResults(ctx, tx, []string{goalID})
		if err != nil {
			return err
		}
		progress := make([]float64, 0, len(results))
		for _, k := range results {
			progress = append(progress, k.Progress)
		}
		values, err := json.Marshal(changed)
		if err != nil {
			return fmt.Errorf("check in to goal encode error: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `WITH noted AS (
				UPDATE thunderdome.goal SET status = $2, status_note = $3, updated_at = NOW() WHERE id = $1
			)
			INSERT INTO thunderdome.goal_update (goal_id, status, note, progress, key_results)
			VALUES ($1, $2, $3, $4, $5::jsonb)`, goalID, checkIn.Status, checkIn.Note,
			thunderdome.ObjectiveProgress(progress, nil), string(values)); err != nil {
			return fmt.Errorf("check in to goal error: %w", err)
		}

		return nil
	})
}

// ReviewGoals lists the goals, of the period of a review the user writes, that they can see of the person reviewed
func (s *Service) ReviewGoals(ctx context.Context, userID string, pairingID string) ([]*thunderdome.Goal, error) {
	return s.goals(ctx, s.DB, goalReadable("g", "$1::uuid")+` AND EXISTS (SELECT 1 FROM thunderdome.review_pairing p
			JOIN thunderdome.review_cycle c ON c.id = p.cycle_id
			WHERE p.id = $2 AND p.reviewer_id = $1::uuid AND p.subject_id = g.user_id AND c.scope <> 'project'
				AND c.organization_id = g.organization_id AND g.period_start <= c.end_date
				AND g.period_end >= c.start_date AND `+db.ReviewWriterCurrent("c", "$1::uuid")+`)`,
		userID, pairingID)
}

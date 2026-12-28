package retro

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

// retroActionCommentsSQL selects an action's comments, with their reactions, as JSON; the action is aliased ra
const retroActionCommentsSQL = `(SELECT COALESCE(
					json_agg(
						to_jsonb(rac) || jsonb_build_object('reactions', COALESCE((
							SELECT json_agg(rr ORDER BY rr.created_date)
							FROM thunderdome.retro_action_comment_reaction rr
							WHERE rr.comment_id = rac.id
						), '[]'::json))
						ORDER BY rac.created_date
					) FILTER (WHERE rac.id IS NOT NULL), '[]'
				) AS comments
				FROM thunderdome.retro_action_comment rac
				WHERE rac.action_id = ra.id)`

// retroActionDetailSQL selects an action's due date, group id and group name; the action is aliased ra and the
// group rg, joined with retroActionGroupJoinSQL
const retroActionDetailSQL = `COALESCE(to_char(ra.due_date, 'YYYY-MM-DD'), ''), COALESCE(ra.group_id::text, ''), COALESCE(rg.name, '')`

const retroActionGroupJoinSQL = `LEFT JOIN thunderdome.retro_group rg ON rg.id = ra.group_id`

// teamActionSQL is a condition that the action ra is one of the team $1: made in one of its retros or Sprint Reviews
const teamActionSQL = `(ra.retro_id IN (SELECT id FROM thunderdome.retro WHERE team_id = $1)
	OR ra.sprint_review_id IN (SELECT id FROM thunderdome.sprint_review WHERE team_id = $1))`

// retroAssigneesSQL is the assignees u of the action ra, saying who is disabled where its retro belongs
var retroAssigneesSQL = `COALESCE(json_agg(json_build_object('id', u.id, 'name', u.name, 'email', COALESCE(u.email, ''),
		'avatar', u.avatar, 'memberDisabled', EXISTS (SELECT 1 FROM thunderdome.retro dr
			WHERE dr.id = ra.retro_id AND ` + db.SessionDisabled("retro", "dr", "u.id") + `)
			OR EXISTS (SELECT 1 FROM thunderdome.sprint_review ds
			WHERE ds.id = ra.sprint_review_id AND ` + db.SessionDisabled("sprint_review", "ds", "u.id") + `)))
	FILTER (WHERE u.id IS NOT NULL), '[]') AS assignees`

// retroActionAssigneeAddSQL gives an action to a user, if they could take part in the retro: $1 is the action, $2 the
// user and $3 the retro
var retroActionAssigneeAddSQL = `INSERT INTO thunderdome.retro_action_assignee (action_id, user_id)
		SELECT a.id, $2::uuid FROM thunderdome.retro_action a
		JOIN thunderdome.retro r ON r.id = a.retro_id
		WHERE a.id = $1 AND a.retro_id = $3 AND (
			r.owner_id = $2::uuid
			OR EXISTS (SELECT 1 FROM thunderdome.retro_user ru WHERE ru.retro_id = r.id AND ru.user_id = $2::uuid)
			OR EXISTS (SELECT 1 FROM thunderdome.active_team_user tu WHERE tu.team_id = r.team_id AND tu.user_id = $2::uuid)
		) AND NOT ` + db.SessionDisabled("retro", "r", "$2::uuid") + `;`

// CreateRetroAction adds a new action to the retro, optionally due on a date (YYYY-MM-DD), from one of its groups and
// given to assignees, who are skipped unless they could be assigned to it afterwards
func (d *Service) CreateRetroAction(retroID string, userID string, content string, dueDate string, groupID string, assigneeIDs []string) ([]*thunderdome.RetroAction, error) {
	dueDate, err := thunderdome.ParseRetroActionDueDate(dueDate)
	if err != nil {
		return nil, err
	}
	if groupID != "" {
		var exists bool
		if err := d.DB.QueryRow(
			`SELECT EXISTS (SELECT 1 FROM thunderdome.retro_group WHERE id::text = $1 AND retro_id = $2);`, groupID, retroID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("retro action group lookup error: %v", err)
		}
		if !exists {
			return nil, thunderdome.ErrRetroActionGroupInvalid
		}
	}
	tx, err := d.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("insert retro_action begin error: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	var actionID string
	if err := tx.QueryRow(
		`INSERT INTO thunderdome.retro_action (retro_id, content, due_date, group_id)
		VALUES ($1, $2, NULLIF($3::text, '')::date, NULLIF($4::text, '')::uuid) RETURNING id;`, retroID, content, dueDate, groupID,
	).Scan(&actionID); err != nil {
		return nil, fmt.Errorf("insert retro_action error: %v", err)
	}
	seen := make(map[string]struct{}, len(assigneeIDs))
	for _, assigneeID := range assigneeIDs {
		if _, err := uuid.Parse(assigneeID); err != nil {
			continue
		}
		if _, dup := seen[assigneeID]; dup {
			continue
		}
		seen[assigneeID] = struct{}{}
		if _, err := tx.Exec(retroActionAssigneeAddSQL, actionID, assigneeID, retroID); err != nil {
			return nil, fmt.Errorf("insert retro_action assignee error: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("insert retro_action commit error: %v", err)
	}

	actions := d.GetRetroActions(retroID)

	return actions, nil
}

// UpdateRetroAction updates an action's content, status and, when dueDate is given, its due date (empty clears it)
func (d *Service) UpdateRetroAction(retroID string, actionID string, content string, completed bool, dueDate *string) (Actions []*thunderdome.RetroAction, DeleteError error) {
	setDueDate := dueDate != nil
	due := ""
	if setDueDate {
		parsed, err := thunderdome.ParseRetroActionDueDate(*dueDate)
		if err != nil {
			return nil, err
		}
		due = parsed
	}
	if _, err := d.DB.Exec(
		`UPDATE thunderdome.retro_action SET completed = $2, content = $3, updated_date = NOW(),
		due_date = CASE WHEN $5::boolean THEN NULLIF($6::text, '')::date ELSE due_date END
		WHERE id = $1 AND retro_id = $4;`, actionID, completed, content, retroID, setDueDate, due); err != nil {
		return nil, fmt.Errorf("update retro_action error: %v", err)
	}

	actions := d.GetRetroActions(retroID)

	return actions, nil
}

// DeleteRetroAction removes a goal from the current board by ID
func (d *Service) DeleteRetroAction(retroID string, userID string, actionID string) ([]*thunderdome.RetroAction, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_action WHERE id = $1 AND retro_id = $2;`, actionID, retroID); err != nil {
		return nil, fmt.Errorf("delete retro_action error: %v", err)
	}

	actions := d.GetRetroActions(retroID)

	return actions, nil
}

// GetRetroActions retrieves retro actions from the DB
func (d *Service) GetRetroActions(retroID string) []*thunderdome.RetroAction {
	var actions = make([]*thunderdome.RetroAction, 0)

	actionRows, actionsErr := d.DB.Query(
		`SELECT ra.id, ra.content, ra.completed, `+retroActionDetailSQL+`,
		`+retroActionCommentsSQL+` AS comments,
 		`+retroAssigneesSQL+`
		FROM thunderdome.retro_action ra
		`+retroActionGroupJoinSQL+`
		LEFT JOIN thunderdome.retro_action_assignee as t ON t.action_id = ra.id
		LEFT JOIN thunderdome.users u ON t.user_id = u.id
		WHERE ra.retro_id = $1
		GROUP BY ra.id, rg.id
		ORDER BY MAX(ra.created_date) ASC;`,
		retroID,
	)
	if actionsErr == nil {
		defer actionRows.Close()
		for actionRows.Next() {
			var ri = &thunderdome.RetroAction{
				RetroID:   retroID,
				Comments:  make([]*thunderdome.RetroActionComment, 0),
				Assignees: make([]*thunderdome.User, 0),
			}
			var comments string
			var assignees string
			if err := actionRows.Scan(&ri.ID, &ri.Content, &ri.Completed, &ri.DueDate, &ri.GroupID, &ri.GroupName, &comments, &assignees); err != nil {
				d.Logger.Error("get retro actions error", zap.Error(err))
			} else {
				if jsonErr := json.Unmarshal([]byte(comments), &ri.Comments); jsonErr != nil {
					d.Logger.Error("retro action comments json error", zap.Error(jsonErr))
				}
				jsonErr := json.Unmarshal([]byte(assignees), &ri.Assignees)
				if jsonErr != nil {
					d.Logger.Error("retro action assignees json error", zap.Error(jsonErr))
				}
				for i, assignee := range ri.Assignees {
					if assignee.Email != "" {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.Email)
					} else {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.ID)
					}
				}
				actions = append(actions, ri)
			}
		}
	}

	return actions
}

// GetTeamRetroActions retrieves retro actions for the team, leaving out those of excludeRetroID when it is given
func (d *Service) GetTeamRetroActions(teamID string, limit int, offset int, completed bool, excludeRetroID string) ([]*thunderdome.RetroAction, int, error) {
	var actions = make([]*thunderdome.RetroAction, 0)
	var count int

	e := d.DB.QueryRow(
		`SELECT COUNT(*) FROM thunderdome.retro_action ra
				WHERE `+teamActionSQL+` AND ra.completed = $2 AND ($3 = '' OR ra.retro_id::text IS DISTINCT FROM $3);`,
		teamID,
		completed,
		excludeRetroID,
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get team retro actions count query error: %v", e)
	}

	actionRows, err := d.DB.Query(
		`SELECT ra.id, ra.content, ra.completed, COALESCE(ra.retro_id::text, ''),
				COALESCE(ra.sprint_review_id::text, ''), `+retroActionDetailSQL+`,
				`+retroActionCommentsSQL+` AS comments,
				`+retroAssigneesSQL+`
				FROM thunderdome.retro_action ra
				`+retroActionGroupJoinSQL+`
				LEFT JOIN thunderdome.retro_action_assignee as t ON t.action_id = ra.id
				LEFT JOIN thunderdome.users u ON t.user_id = u.id
				WHERE `+teamActionSQL+` AND ra.completed = $2
				AND ($5 = '' OR ra.retro_id::text IS DISTINCT FROM $5)
				GROUP BY ra.id, ra.created_date, rg.id
				ORDER BY ra.created_date DESC
				LIMIT $3 OFFSET $4;`,
		teamID,
		completed,
		limit,
		offset,
		excludeRetroID,
	)
	if err == nil {
		defer actionRows.Close()
		for actionRows.Next() {
			var ri = &thunderdome.RetroAction{
				Comments:  make([]*thunderdome.RetroActionComment, 0),
				Assignees: make([]*thunderdome.User, 0),
			}
			var comments string
			var assignees string
			if err := actionRows.Scan(&ri.ID, &ri.Content, &ri.Completed, &ri.RetroID, &ri.SprintReviewID, &ri.DueDate, &ri.GroupID,
				&ri.GroupName, &comments, &assignees); err != nil {
				d.Logger.Error("get retro actions error", zap.Error(err))
			} else {
				jsonErr := json.Unmarshal([]byte(comments), &ri.Comments)
				if jsonErr != nil {
					d.Logger.Error("retro action comments json error", zap.Error(jsonErr))
				}
				jsonErr = json.Unmarshal([]byte(assignees), &ri.Assignees)
				if jsonErr != nil {
					d.Logger.Error("retro action assignees json error", zap.Error(jsonErr))
				}
				for i, assignee := range ri.Assignees {
					if assignee.Email != "" {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.Email)
					} else {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.ID)
					}
				}
				actions = append(actions, ri)
			}
		}
	} else {
		return actions, count, fmt.Errorf("get retro actions error: %v", err)
	}

	return actions, count, nil
}

// GetUserRetroActions retrieves retro actions assigned to the user, optionally filtered to a single team
func (d *Service) GetUserRetroActions(userID string, teamID string, limit int, offset int, completed bool) ([]*thunderdome.RetroAction, int, error) {
	var actions = make([]*thunderdome.RetroAction, 0)
	var count int

	e := d.DB.QueryRow(
		`WITH user_teams AS (
				SELECT t.id
				FROM thunderdome.active_team_user tu
				JOIN thunderdome.team t ON t.id = tu.team_id
				WHERE tu.user_id = $1
			),
			filtered_teams AS (
				SELECT id
				FROM user_teams
				WHERE $2 = '' OR id = $2::uuid
			)
			SELECT COUNT(DISTINCT ra.id)
			FROM thunderdome.retro_action ra
			LEFT JOIN thunderdome.retro r ON r.id = ra.retro_id
			LEFT JOIN thunderdome.sprint_review sr ON sr.id = ra.sprint_review_id
			JOIN filtered_teams ft ON ft.id = COALESCE(r.team_id, sr.team_id)
			JOIN thunderdome.retro_action_assignee raa ON raa.action_id = ra.id
			WHERE raa.user_id = $1 AND ra.completed = $3;`,
		userID,
		teamID,
		completed,
	).Scan(
		&count,
	)
	if e != nil {
		return nil, count, fmt.Errorf("get user retro actions count query error: %v", e)
	}

	actionRows, err := d.DB.Query(
		`WITH user_teams AS (
				SELECT t.id, t.name
				FROM thunderdome.active_team_user tu
				JOIN thunderdome.team t ON t.id = tu.team_id
				WHERE tu.user_id = $1
			),
			filtered_teams AS (
				SELECT id, name
				FROM user_teams
				WHERE $2 = '' OR id = $2::uuid
			)
			SELECT ra.id, ra.content, ra.completed, COALESCE(ra.retro_id::text, ''),
				COALESCE(ra.sprint_review_id::text, ''), `+retroActionDetailSQL+`, ft.id, ft.name,
				`+retroActionCommentsSQL+` AS comments,
				`+retroAssigneesSQL+`
			FROM thunderdome.retro_action ra
			LEFT JOIN thunderdome.retro r ON r.id = ra.retro_id
			LEFT JOIN thunderdome.sprint_review sr ON sr.id = ra.sprint_review_id
			`+retroActionGroupJoinSQL+`
			JOIN filtered_teams ft ON ft.id = COALESCE(r.team_id, sr.team_id)
			JOIN thunderdome.retro_action_assignee current_assignee ON current_assignee.action_id = ra.id AND current_assignee.user_id = $1
			LEFT JOIN thunderdome.retro_action_assignee t ON t.action_id = ra.id
			LEFT JOIN thunderdome.users u ON t.user_id = u.id
			WHERE ra.completed = $3
			GROUP BY ra.id, ra.created_date, ft.id, ft.name, rg.id
			ORDER BY ra.created_date DESC
			LIMIT $4 OFFSET $5;`,
		userID,
		teamID,
		completed,
		limit,
		offset,
	)
	if err == nil {
		defer actionRows.Close()
		for actionRows.Next() {
			var ri = &thunderdome.RetroAction{
				Comments:  make([]*thunderdome.RetroActionComment, 0),
				Assignees: make([]*thunderdome.User, 0),
			}
			var comments string
			var assignees string
			if err := actionRows.Scan(&ri.ID, &ri.Content, &ri.Completed, &ri.RetroID, &ri.SprintReviewID, &ri.DueDate, &ri.GroupID,
				&ri.GroupName, &ri.TeamID, &ri.TeamName, &comments, &assignees); err != nil {
				d.Logger.Error("get user retro actions error", zap.Error(err))
			} else {
				jsonErr := json.Unmarshal([]byte(comments), &ri.Comments)
				if jsonErr != nil {
					d.Logger.Error("user retro action comments json error", zap.Error(jsonErr))
				}
				jsonErr = json.Unmarshal([]byte(assignees), &ri.Assignees)
				if jsonErr != nil {
					d.Logger.Error("user retro action assignees json error", zap.Error(jsonErr))
				}
				for i, assignee := range ri.Assignees {
					if assignee.Email != "" {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.Email)
					} else {
						ri.Assignees[i].GravatarHash = db.CreateGravatarHash(assignee.ID)
					}
				}
				actions = append(actions, ri)
			}
		}
	} else {
		return actions, count, fmt.Errorf("get user retro actions error: %v", err)
	}

	return actions, count, nil
}

// RetroActionAssigneeAdd adds an assignee to a retro action
func (d *Service) RetroActionAssigneeAdd(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error) {
	if _, err := d.DB.Exec(retroActionAssigneeAddSQL, actionID, userID, retroID); err != nil {
		return nil, fmt.Errorf("RetroActionAssigneeAdd error: %v", err)
	}

	actions := d.GetRetroActions(retroID)

	return actions, nil
}

// RetroActionAssigneeDelete deletes a retro action assignee
func (d *Service) RetroActionAssigneeDelete(retroID string, actionID string, userID string) ([]*thunderdome.RetroAction, error) {
	if _, err := d.DB.Exec(
		`DELETE FROM thunderdome.retro_action_assignee aa
		USING thunderdome.retro_action a
		WHERE aa.action_id = $1 AND aa.user_id = $2 AND a.id = aa.action_id AND a.retro_id = $3;`,
		actionID,
		userID,
		retroID,
	); err != nil {
		return nil, fmt.Errorf("RetroActionAssigneeDelete error: %v", err)
	}

	actions := d.GetRetroActions(retroID)

	return actions, nil
}

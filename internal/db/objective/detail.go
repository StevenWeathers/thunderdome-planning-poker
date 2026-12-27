package objective

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/riskref"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// canCheckIn says whether the viewer is the objective's owner or an admin of what owns it
func canCheckIn(ctx context.Context, q queryer, viewer thunderdome.ItemViewer, objectiveID string) (bool, error) {
	var allowed bool
	if err := q.QueryRowContext(ctx,
		`SELECT COALESCE(o.owner_user_id::text = $1, FALSE) OR `+
			access("o.team_id", "o.department_id", "o.organization_id", "$1", true, true)+`
		FROM thunderdome.objective o WHERE o.id = $2`, viewerParam(viewer), objectiveID).Scan(&allowed); err != nil {
		return false, fmt.Errorf("check objective check-in error: %w", err)
	}

	return allowed, nil
}

// itemWork is the SQL over the work item `i` for how many items it stands for, and how many of those are done: itself,
// or the items under it when it is an epic
func itemWork(source string, done bool) string {
	condition := ``
	if done {
		condition = ` AND s.category = 'done'`
	}
	if source == thunderdome.KeyResultSourceEpics {
		return `(SELECT COUNT(*) FROM thunderdome.project_item c
			JOIN thunderdome.item_status s ON s.id = c.status_id AND NOT s.not_delivered
			WHERE c.archived_at IS NULL AND (c.parent_id = i.id OR (c.id = i.id AND NOT EXISTS (
				SELECT 1 FROM thunderdome.project_item x WHERE x.parent_id = i.id)))` + condition + `)`
	}

	return `(SELECT COUNT(*) FROM thunderdome.item_status s WHERE s.id = i.status_id AND NOT s.not_delivered
		AND i.archived_at IS NULL` + condition + `)`
}

// linkedTable is the table of what a key result of the source counts, and the column of it
func linkedTable(source string) (string, string, string, error) {
	switch source {
	case thunderdome.KeyResultSourceItems, thunderdome.KeyResultSourceEpics:
		return thunderdome.ObjectiveRelatedItems, "objective_key_result_item", "item_id", nil
	case thunderdome.KeyResultSourceReleases:
		return thunderdome.ObjectiveRelatedReleases, "objective_key_result_release", "release_id", nil
	case thunderdome.KeyResultSourceInitiatives:
		return thunderdome.ObjectiveRelatedInitiatives, "objective_key_result_initiative", "initiative_id", nil
	}

	return "", "", "", thunderdome.ErrObjectiveRelatedInvalid
}

// listLinked gets what a key result counts that the viewer can open, and how many it counts in all
func (s *Service) listLinked(ctx context.Context, k *thunderdome.ObjectiveKeyResult, viewer thunderdome.ItemViewer,
) ([]thunderdome.ObjectiveRelated, int, error) {
	linked := make([]thunderdome.ObjectiveRelated, 0)
	kind, table, _, err := linkedTable(k.Source)
	if err != nil {
		return linked, 0, nil
	}

	var query string
	switch kind {
	case thunderdome.ObjectiveRelatedInitiatives:
		query = `SELECT o.id, o.title, '', COALESCE(t.name, d.name, org.name, ''), '', work.done, work.total,
				COALESCE(o.team_id::text, ''), COALESCE(o.department_id::text, ''),
				COALESCE(o.organization_id::text, (SELECT od.organization_id::text
					FROM thunderdome.organization_department od WHERE od.id = o.department_id), '')
			FROM thunderdome.objective_key_result_initiative l JOIN thunderdome.initiative o ON o.id = l.initiative_id
			LEFT JOIN thunderdome.team t ON t.id = o.team_id
			LEFT JOIN thunderdome.organization_department d ON d.id = o.department_id
			LEFT JOIN thunderdome.organization org ON org.id = o.organization_id
			` + initiativeWork + `
			WHERE l.key_result_id = $2 AND ` + Readable("o", "$1") + `
			ORDER BY LOWER(o.title), o.id`
	case thunderdome.ObjectiveRelatedItems:
		query = `SELECT i.id, i.title, COALESCE(i.item_key, ''), project.name, project.id::text,
				` + itemWork(k.Source, true) + `, ` + itemWork(k.Source, false) + `, '', '', ''
			FROM thunderdome.objective_key_result_item l JOIN thunderdome.project_item i ON i.id = l.item_id
			JOIN thunderdome.project ON project.id = i.project_id
			WHERE l.key_result_id = $2 AND ` + project.VisibleTo("$1") + ` AND ` + project.Active + `
			ORDER BY i.item_key, i.id`
	default:
		query = `SELECT rel.id, rel.name, '', project.name, project.id::text,
				(SELECT COUNT(*) FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id
					WHERE i.release_id = rel.id AND i.archived_at IS NULL AND NOT s.not_delivered AND s.category = 'done'),
				(SELECT COUNT(*) FROM thunderdome.project_item i JOIN thunderdome.item_status s ON s.id = i.status_id
					WHERE i.release_id = rel.id AND i.archived_at IS NULL AND NOT s.not_delivered), '', '', ''
			FROM thunderdome.objective_key_result_release l JOIN thunderdome.project_release rel ON rel.id = l.release_id
			JOIN thunderdome.project ON project.id = rel.project_id
			WHERE l.key_result_id = $2 AND ` + project.VisibleTo("$1") + ` AND ` + project.Active + `
			ORDER BY LOWER(rel.name), rel.id`
	}
	rows, err := s.DB.QueryContext(ctx, query, viewerParam(viewer), k.ID)
	if err != nil {
		return nil, 0, fmt.Errorf("list key result work error: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var related thunderdome.ObjectiveRelated
		if err := rows.Scan(&related.ID, &related.Title, &related.Key, &related.Detail, &related.ProjectID,
			&related.Done, &related.Total, &related.TeamID, &related.DepartmentID, &related.OrganizationID); err != nil {
			return nil, 0, fmt.Errorf("scan key result work error: %w", err)
		}
		linked = append(linked, related)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list key result work error: %w", err)
	}

	var count int
	if err := s.DB.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.`+table+` WHERE key_result_id = $1`, k.ID).Scan(&count); err != nil {
		return nil, 0, fmt.Errorf("count key result work error: %w", err)
	}

	return linked, max(count-len(linked), 0), nil
}

// listUpdates gets the check-ins of an objective, the latest first
func (s *Service) listUpdates(ctx context.Context, objectiveID string, viewer thunderdome.ItemViewer,
) ([]thunderdome.ObjectiveUpdate, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT u.id, COALESCE(u.user_id::text, ''), COALESCE(us.name, ''), u.status, u.note, u.progress,
			u.key_results::text, u.created_at
		FROM thunderdome.objective_update u LEFT JOIN thunderdome.users us ON us.id = u.user_id
		WHERE u.objective_id = $1 ORDER BY u.created_at DESC, u.id LIMIT `+fmt.Sprint(thunderdome.ObjectiveUpdatesLimit),
		objectiveID)
	if err != nil {
		return nil, fmt.Errorf("list objective updates error: %w", err)
	}
	defer rows.Close()

	updates := make([]thunderdome.ObjectiveUpdate, 0)
	for rows.Next() {
		var update thunderdome.ObjectiveUpdate
		var values string
		if err := rows.Scan(&update.ID, &update.UserID, &update.UserName, &update.Status, &update.Note,
			&update.Progress, &values, &update.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan objective update error: %w", err)
		}
		if err := json.Unmarshal([]byte(values), &update.KeyResults); err != nil || update.KeyResults == nil {
			update.KeyResults = make([]thunderdome.ObjectiveUpdateValue, 0)
		}
		updates = append(updates, update)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list objective updates error: %w", err)
	}

	if s.RisksOff {
		return updates, nil
	}

	ids := make([]string, 0, len(updates))
	for _, u := range updates {
		ids = append(ids, u.ID)
	}
	linked, err := riskref.List(ctx, s.DB, "objective_update_risk", "update_id", ids, s.riskFilter(viewer))
	if err != nil {
		return nil, err
	}
	for i := range updates {
		updates[i].Risks = linked[updates[i].ID]
	}

	return updates, nil
}

// GetObjective gets an objective with its key results and the work they count as far as the viewer can open it, the
// objectives that roll up to it that they can open, and its check-ins
func (s *Service) GetObjective(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	objectiveID string,
) (*thunderdome.ObjectiveDetail, error) {
	o, err := s.getObjective(ctx, s.DB, scope, viewer, objectiveID)
	if err != nil {
		return nil, err
	}
	detail := &thunderdome.ObjectiveDetail{Objective: *o}

	results, err := listKeyResults(ctx, s.DB, `k.objective_id = $1`, objectiveID)
	if err != nil {
		return nil, err
	}
	detail.KeyResults = make([]thunderdome.ObjectiveKeyResultDetail, 0, len(results))
	for _, k := range results {
		linked, hidden, err := s.listLinked(ctx, k, viewer)
		if err != nil {
			return nil, err
		}
		detail.KeyResults = append(detail.KeyResults, thunderdome.ObjectiveKeyResultDetail{
			ObjectiveKeyResult: *k, Linked: linked, HiddenCount: hidden,
		})
	}

	if detail.Children, err = queryObjectives(ctx, s.DB, "list objective children", selectObjectives(
		`o.parent_id = $2 AND `+Readable("o", "$1"), `ORDER BY LOWER(o.title), o.id`),
		viewerParam(viewer), objectiveID); err != nil {
		return nil, err
	}
	if err := s.fillProgress(ctx, s.DB, detail.Children); err != nil {
		return nil, err
	}
	if detail.Updates, err = s.listUpdates(ctx, objectiveID, viewer); err != nil {
		return nil, err
	}
	if detail.CanCheckIn, err = canCheckIn(ctx, s.DB, viewer, objectiveID); err != nil {
		return nil, err
	}

	return detail, nil
}

// lockObjective locks one of an owner's objectives for a change that depends on what it has
func lockObjective(ctx context.Context, tx *sql.Tx, column string, ownerID string, objectiveID string) error {
	var locked string
	err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.objective WHERE `+column+` = $1 AND id = $2 FOR UPDATE`, ownerID, objectiveID,
	).Scan(&locked)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrObjectiveNotFound
	}
	if err != nil {
		return fmt.Errorf("lock objective error: %w", err)
	}

	return nil
}

// CheckIn records how sure the owner is and what they say, with new values for manual key results, and keeps the
// progress it came to. Only the owner and the admins of what owns the objective may. The check-in must be normalized.
func (s *Service) CheckIn(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	objectiveID string, checkIn thunderdome.ObjectiveCheckIn,
) (*thunderdome.ObjectiveUpdate, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("check in to objective error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockObjective(ctx, tx, column, ownerID, objectiveID); err != nil {
		return nil, err
	}
	allowed, err := canCheckIn(ctx, tx, viewer, objectiveID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, thunderdome.ErrObjectiveForbidden
	}

	changed := make([]thunderdome.ObjectiveUpdateValue, 0, len(checkIn.Values))
	for _, value := range checkIn.Values {
		var title string
		if err := tx.QueryRowContext(ctx,
			`UPDATE thunderdome.objective_key_result SET current_value = $3, updated_at = NOW()
			WHERE id = $1 AND objective_id = $2 AND source = 'manual' RETURNING title`,
			value.KeyResultID, objectiveID, value.Value).Scan(&title); errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrObjectiveInvalid
		} else if err != nil {
			return nil, fmt.Errorf("check in to objective error: %w", err)
		}
		changed = append(changed, thunderdome.ObjectiveUpdateValue{KeyResultID: value.KeyResultID, Title: title,
			Value: value.Value})
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective SET status = $2, status_note = $3, updated_at = NOW() WHERE id = $1`,
		objectiveID, checkIn.Status, checkIn.Note); err != nil {
		return nil, fmt.Errorf("check in to objective error: %w", err)
	}

	progress, err := s.progressOf(ctx, tx, []string{objectiveID})
	if err != nil {
		return nil, err
	}
	values, err := json.Marshal(changed)
	if err != nil {
		return nil, fmt.Errorf("check in to objective error: %w", err)
	}

	update := thunderdome.ObjectiveUpdate{Status: checkIn.Status, Note: checkIn.Note, Progress: progress[objectiveID],
		KeyResults: changed, UserID: viewer.UserID}
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.objective_update (objective_id, user_id, status, note, progress, key_results)
		VALUES ($1, NULLIF($2, '')::uuid, $3, $4, $5, $6::jsonb)
		RETURNING id, created_at, COALESCE((SELECT name FROM thunderdome.users WHERE id = NULLIF($2, '')::uuid), '')`,
		objectiveID, viewer.UserID, checkIn.Status, checkIn.Note, update.Progress, string(values),
	).Scan(&update.ID, &update.CreatedAt, &update.UserName); err != nil {
		return nil, fmt.Errorf("check in to objective error: %w", err)
	}
	if !s.RisksOff {
		for _, riskID := range checkIn.RiskIDs {
			if err := riskref.Link(ctx, tx, "objective_update_risk", "update_id", update.ID, column, ownerID, riskID, true,
				s.riskFilter(viewer)); err != nil {
				return nil, err
			}
		}
		linked, err := riskref.List(ctx, tx, "objective_update_risk", "update_id", []string{update.ID},
			s.riskFilter(viewer))
		if err != nil {
			return nil, err
		}
		update.Risks = linked[update.ID]
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("check in to objective error: %w", err)
	}

	return &update, nil
}

// AddKeyResult adds a key result to an objective of the owner. The input must be normalized.
func (s *Service) AddKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string,
	input thunderdome.KeyResultInput,
) (*thunderdome.ObjectiveKeyResult, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("add key result error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the objective is locked so that the limit holds for requests at the same time
	if err := lockObjective(ctx, tx, column, ownerID, objectiveID); err != nil {
		return nil, err
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.objective_key_result WHERE objective_id = $1`, objectiveID).Scan(&count); err != nil {
		return nil, fmt.Errorf("add key result error: %w", err)
	}
	if count >= thunderdome.ObjectiveMaxKeyResults {
		return nil, thunderdome.ErrObjectiveKeyResultsFull
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.objective_key_result (objective_id, title, unit, source, start_value, target_value,
			current_value, position)
		VALUES ($1, $2, $3, $4, $5, $6, $7, (SELECT COALESCE(MAX(position) + 1, 0)
			FROM thunderdome.objective_key_result WHERE objective_id = $1)) RETURNING id`,
		objectiveID, input.Title, input.Unit, input.Source, input.StartValue, input.TargetValue, input.CurrentValue,
	).Scan(&id); err != nil {
		return nil, fmt.Errorf("add key result error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective SET updated_at = NOW() WHERE id = $1`, objectiveID); err != nil {
		return nil, fmt.Errorf("add key result error: %w", err)
	}
	results, err := listKeyResults(ctx, tx, `k.id = $1`, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("add key result error: %w", err)
	}

	return results[0], nil
}

// UpdateKeyResult replaces a key result's title, unit, how it is measured and its values. What it counts is dropped
// when it is measured another way. The input must be normalized.
func (s *Service) UpdateKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string,
	keyResultID string, input thunderdome.KeyResultInput,
) (*thunderdome.ObjectiveKeyResult, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("update key result error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := lockObjective(ctx, tx, column, ownerID, objectiveID); err != nil {
		return nil, err
	}
	var source string
	if err := tx.QueryRowContext(ctx,
		`SELECT source FROM thunderdome.objective_key_result WHERE id = $1 AND objective_id = $2 FOR UPDATE`,
		keyResultID, objectiveID).Scan(&source); errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrObjectiveNotFound
	} else if err != nil {
		return nil, fmt.Errorf("update key result error: %w", err)
	}

	if source != input.Source {
		for _, table := range []string{"objective_key_result_item", "objective_key_result_release",
			"objective_key_result_initiative"} {
			if _, err := tx.ExecContext(ctx,
				`DELETE FROM thunderdome.`+table+` WHERE key_result_id = $1`, keyResultID); err != nil {
				return nil, fmt.Errorf("update key result error: %w", err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective_key_result SET title = $3, unit = $4, source = $5, start_value = $6,
			target_value = $7, current_value = $8, updated_at = NOW()
		WHERE id = $1 AND objective_id = $2`,
		keyResultID, objectiveID, input.Title, input.Unit, input.Source, input.StartValue, input.TargetValue,
		input.CurrentValue); err != nil {
		return nil, fmt.Errorf("update key result error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective SET updated_at = NOW() WHERE id = $1`, objectiveID); err != nil {
		return nil, fmt.Errorf("update key result error: %w", err)
	}
	results, err := listKeyResults(ctx, tx, `k.id = $1`, keyResultID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("update key result error: %w", err)
	}

	return results[0], nil
}

// DeleteKeyResult removes a key result from an objective of the owner, not the work it counted
func (s *Service) DeleteKeyResult(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string,
	keyResultID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.objective_key_result k USING thunderdome.objective o
		WHERE o.id = k.objective_id AND o.`+column+` = $1 AND o.id = $2 AND k.id = $3`,
		ownerID, objectiveID, keyResultID)
	if err != nil {
		return fmt.Errorf("delete key result error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrObjectiveNotFound, err)
	}

	return nil
}

// candidates is the SQL over what a key result of the source may count in an owner, where $1 is the owner's ID, $2 the
// viewer's, empty for a global admin, and $3 the text to find it by. The columns are the ID, title, key, project's name
// and project's ID.
func candidates(source string, column string) (string, error) {
	owner := project.OwnerProjects(column, "$1::uuid")
	open := project.OpenTo("$2") + ` AND ` + project.Active

	switch source {
	case thunderdome.KeyResultSourceItems, thunderdome.KeyResultSourceEpics:
		join, level := "", ""
		if source == thunderdome.KeyResultSourceEpics {
			join = ` JOIN thunderdome.item_type ty ON ty.id = i.type_id`
			level = ` AND ty.hierarchy_level = 0`
		}

		return `SELECT i.id, i.title, COALESCE(i.item_key, ''), project.name, project.id::text
			FROM thunderdome.project_item i JOIN thunderdome.project ON project.id = i.project_id` + join + `
			WHERE ` + owner + ` AND ` + open + ` AND i.archived_at IS NULL` + level + `
				AND ($3::text = '' OR strpos(lower(i.item_key), $3::text) > 0 OR strpos(lower(i.title), $3::text) > 0)`, nil
	case thunderdome.KeyResultSourceReleases:
		return `SELECT rel.id, rel.name, '', project.name, project.id::text
			FROM thunderdome.project_release rel JOIN thunderdome.project ON project.id = rel.project_id
			WHERE ` + owner + ` AND ` + open + ` AND ($3::text = '' OR strpos(lower(rel.name), $3::text) > 0)`, nil
	case thunderdome.KeyResultSourceInitiatives:
		// the initiatives of the owner and below it that the viewer can open
		return `SELECT o.id, o.title, '', COALESCE(t.name, d.name, org.name, ''), ''
			FROM thunderdome.initiative o
			LEFT JOIN thunderdome.team t ON t.id = o.team_id
			LEFT JOIN thunderdome.organization_department d ON d.id = o.department_id
			LEFT JOIN thunderdome.organization org ON org.id = o.organization_id
			WHERE ` + inScope(column, "$1::uuid") + ` AND ` + Readable("o", "$2") + `
				AND ($3::text = '' OR strpos(lower(o.title), $3::text) > 0)`, nil
	}

	return "", thunderdome.ErrObjectiveRelatedInvalid
}

// keyResultSource gets how a key result of an owner's objective is measured
func keyResultSource(ctx context.Context, q queryer, column string, ownerID string, objectiveID string,
	keyResultID string,
) (string, error) {
	var source string
	err := q.QueryRowContext(ctx,
		`SELECT k.source FROM thunderdome.objective_key_result k JOIN thunderdome.objective o ON o.id = k.objective_id
		WHERE o.`+column+` = $1 AND o.id = $2 AND k.id = $3`, ownerID, objectiveID, keyResultID).Scan(&source)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrObjectiveNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get key result error: %w", err)
	}

	return source, nil
}

// ListCandidates finds what a key result may count that it doesn't yet: of the kind its source needs, in what the owner
// has, and that the viewer can open
func (s *Service) ListCandidates(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	objectiveID string, keyResultID string, text string,
) ([]thunderdome.ObjectiveRelated, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	source, err := keyResultSource(ctx, s.DB, column, ownerID, objectiveID, keyResultID)
	if err != nil {
		return nil, err
	}
	query, err := candidates(source, column)
	if err != nil {
		return nil, err
	}
	_, table, linkColumn, err := linkedTable(source)
	if err != nil {
		return nil, err
	}
	text = strings.ToLower(strings.TrimSpace(strings.ToValidUTF8(text, "")))
	if len([]rune(text)) > thunderdome.ObjectiveSearchMaxLength {
		return nil, thunderdome.ErrObjectiveRelatedInvalid
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT c.id, c.title, c.key, c.detail, c.project_id FROM (`+query+`) AS c(id, title, key, detail, project_id)
		WHERE NOT EXISTS (SELECT 1 FROM thunderdome.`+table+` l WHERE l.key_result_id = $4 AND l.`+linkColumn+` = c.id)
		ORDER BY LOWER(c.title), c.id LIMIT `+fmt.Sprint(thunderdome.ObjectiveCandidatesLimit),
		ownerID, viewerParam(viewer), text, keyResultID)
	if err != nil {
		return nil, fmt.Errorf("list key result candidates error: %w", err)
	}
	defer rows.Close()

	found := make([]thunderdome.ObjectiveRelated, 0)
	for rows.Next() {
		var related thunderdome.ObjectiveRelated
		if err := rows.Scan(&related.ID, &related.Title, &related.Key, &related.Detail, &related.ProjectID); err != nil {
			return nil, fmt.Errorf("scan key result candidate error: %w", err)
		}
		found = append(found, related)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list key result candidates error: %w", err)
	}

	return found, nil
}

// AddRelated makes a key result count a work item, epic or release that the viewer can open and the owner has
func (s *Service) AddRelated(ctx context.Context, scope thunderdome.ObjectiveScope, viewer thunderdome.ItemViewer,
	objectiveID string, keyResultID string, targetID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add key result work error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// the key result is locked so that the limit holds for requests at the same time
	var source string
	if err := tx.QueryRowContext(ctx,
		`SELECT k.source FROM thunderdome.objective_key_result k JOIN thunderdome.objective o ON o.id = k.objective_id
		WHERE o.`+column+` = $1 AND o.id = $2 AND k.id = $3 FOR UPDATE OF k`, ownerID, objectiveID, keyResultID,
	).Scan(&source); errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrObjectiveNotFound
	} else if err != nil {
		return fmt.Errorf("add key result work error: %w", err)
	}
	query, err := candidates(source, column)
	if err != nil {
		return err
	}
	_, table, linkColumn, err := linkedTable(source)
	if err != nil {
		return err
	}

	var allowed bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM (`+query+`) AS c(id, title, key, detail, project_id) WHERE c.id = $4::uuid)`,
		ownerID, viewerParam(viewer), "", targetID).Scan(&allowed); err != nil {
		return fmt.Errorf("check key result work error: %w", err)
	}
	if !allowed {
		return thunderdome.ErrObjectiveRelatedInvalid
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.`+table+` WHERE key_result_id = $1`, keyResultID).Scan(&count); err != nil {
		return fmt.Errorf("count key result work error: %w", err)
	}
	if count >= thunderdome.ObjectiveMaxRelated {
		return thunderdome.ErrObjectiveRelatedFull
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.`+table+` (key_result_id, `+linkColumn+`, created_by)
		VALUES ($1, $2, NULLIF($3, '')::uuid) ON CONFLICT DO NOTHING`, keyResultID, targetID, viewer.UserID); err != nil {
		return fmt.Errorf("add key result work error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.objective SET updated_at = NOW() WHERE id = $1`, objectiveID); err != nil {
		return fmt.Errorf("add key result work error: %w", err)
	}

	return tx.Commit()
}

// RemoveRelated stops a key result counting a work item, epic or release
func (s *Service) RemoveRelated(ctx context.Context, scope thunderdome.ObjectiveScope, objectiveID string,
	keyResultID string, targetID string,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}
	source, err := keyResultSource(ctx, s.DB, column, ownerID, objectiveID, keyResultID)
	if err != nil {
		return err
	}
	_, table, linkColumn, err := linkedTable(source)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.`+table+` WHERE key_result_id = $1 AND `+linkColumn+` = $2`, keyResultID, targetID)
	if err != nil {
		return fmt.Errorf("remove key result work error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrObjectiveNotFound, err)
	}

	return nil
}

// ListItemObjectives gets the objectives the viewer can open whose key results count a work item: itself, the epic it
// is under, or the release it is in
func (s *Service) ListItemObjectives(ctx context.Context, projectID string, itemID string,
	viewer thunderdome.ItemViewer,
) ([]*thunderdome.Objective, error) {
	objectives, err := queryObjectives(ctx, s.DB, "list item objectives", selectObjectives(
		Readable("o", "$1")+` AND EXISTS (SELECT 1 FROM thunderdome.project_item it
				WHERE it.id = $2 AND it.project_id = $3)
			AND EXISTS (SELECT 1 FROM thunderdome.objective_key_result k WHERE k.objective_id = o.id AND (
				EXISTS (SELECT 1 FROM thunderdome.objective_key_result_item l WHERE l.key_result_id = k.id
					AND l.item_id IN (SELECT id FROM thunderdome.project_item WHERE id = $2
						UNION SELECT parent_id FROM thunderdome.project_item WHERE id = $2 AND parent_id IS NOT NULL))
				OR EXISTS (SELECT 1 FROM thunderdome.objective_key_result_release r
					JOIN thunderdome.project_item ri ON ri.release_id = r.release_id
					WHERE r.key_result_id = k.id AND ri.id = $2)))`,
		`ORDER BY o.period_start DESC, LOWER(o.title), o.id`), viewerParam(viewer), itemID, projectID)
	if err != nil {
		return nil, err
	}
	if err := s.fillProgress(ctx, s.DB, objectives); err != nil {
		return nil, err
	}

	return objectives, nil
}

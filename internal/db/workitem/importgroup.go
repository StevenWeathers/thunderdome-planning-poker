package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// importedSprint is what an import made, or found, of a sprint of the other tool
type importedSprint struct {
	ID string `json:"id"`
	// Reused sprints already were the project's, and are left as they were
	Reused bool `json:"reused"`
	// State is planned, active or completed here, which can differ from the other tool's when a sprint is already running
	State string `json:"state"`
}

// importStructures are the sprints and releases an import joins its issues to, by the other tool's ID for each
type importStructures struct {
	Sprints  map[string]importedSprint `json:"sprints"`
	Releases map[string]string         `json:"releases"`
}

// numeric orders IDs as numbers where they are, so that what an import makes comes in the order it was made there
func numeric(a, b string) int {
	x, errA := strconv.Atoi(a)
	y, errB := strconv.Atoi(b)
	if errA == nil && errB == nil && x != y {
		return x - y
	}

	return strings.Compare(a, b)
}

// day is a moment as a day to store, empty when there is none
func day(t time.Time) string {
	if t.IsZero() {
		return ""
	}

	return t.UTC().Format("2006-01-02")
}

// ensureImportStructures makes the sprints and releases the staged issues are in, once for an import, joining those that
// have a name the project already uses. A project runs one sprint at a time, so only one that is running there can
// stay running here, and it isn't one when the project already has one.
func (s *Service) ensureImportStructures(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport,
) (importStructures, error) {
	st := importStructures{Sprints: map[string]importedSprint{}, Releases: map[string]string{}}

	rows, err := tx.QueryContext(ctx,
		`SELECT data->'sprints', data->'releases' FROM thunderdome.project_import_item
		WHERE import_id = $1 ORDER BY position`, imp.ID)
	if err != nil {
		return st, fmt.Errorf("get staged groups: %w", err)
	}
	sprints := map[string]thunderdome.ImportSprint{}
	releases := map[string]thunderdome.ImportRelease{}
	for rows.Next() {
		var rawSprints, rawReleases []byte
		if err := rows.Scan(&rawSprints, &rawReleases); err != nil {
			_ = rows.Close()
			return st, fmt.Errorf("get staged groups: %w", err)
		}
		var itemSprints []thunderdome.ImportSprint
		var itemReleases []thunderdome.ImportRelease
		_ = json.Unmarshal(rawSprints, &itemSprints)
		_ = json.Unmarshal(rawReleases, &itemReleases)
		for _, sp := range itemSprints {
			sprints[sp.ID] = sp
		}
		for _, r := range itemReleases {
			releases[r.ID] = r
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return st, fmt.Errorf("get staged groups: %w", err)
	}
	if err := rows.Close(); err != nil {
		return st, fmt.Errorf("get staged groups: %w", err)
	}

	existing := func(query string) (map[string]string, error) {
		found := map[string]string{}
		rows, err := tx.QueryContext(ctx, query, imp.ProjectID)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id, name string
			if err := rows.Scan(&id, &name); err != nil {
				return nil, err
			}
			found[strings.ToLower(name)] = id
		}

		return found, rows.Err()
	}

	// releases
	have, err := existing(`SELECT id, name FROM thunderdome.project_release WHERE project_id = $1`)
	if err != nil {
		return st, fmt.Errorf("get releases: %w", err)
	}
	for _, id := range sortedKeys(releases) {
		r := releases[id]
		name := cut(r.Name, 100)
		if found, ok := have[strings.ToLower(name)]; ok {
			st.Releases[id] = found
			continue
		}
		var releasedAt any
		if r.Released {
			releasedAt = time.Now().UTC()
			if !r.ReleaseDate.IsZero() {
				releasedAt = r.ReleaseDate.UTC().Add(12 * time.Hour)
			}
		}
		var releaseID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_release (project_id, name, description, start_date, target_date, released_at,
				created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NULLIF($5, '')::date, $6, $7) RETURNING id`,
			imp.ProjectID, name, r.Description, day(r.StartDate), day(r.ReleaseDate), releasedAt, imp.UserID,
		).Scan(&releaseID); err != nil {
			return st, fmt.Errorf("create release: %w", err)
		}
		st.Releases[id] = releaseID
		have[strings.ToLower(name)] = releaseID
	}

	// sprints
	have, err = existing(`SELECT id, name FROM thunderdome.project_sprint WHERE project_id = $1`)
	if err != nil {
		return st, fmt.Errorf("get sprints: %w", err)
	}
	var running bool
	if err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.project_sprint
			WHERE project_id = $1 AND started_at IS NOT NULL AND completed_at IS NULL)`, imp.ProjectID).Scan(&running); err != nil {
		return st, fmt.Errorf("get running sprint: %w", err)
	}
	// the one that stays running is the one that began last
	ids := sortedKeys(sprints)
	runningID := ""
	for _, id := range ids {
		sp := sprints[id]
		if sp.State == thunderdome.ImportSprintActive && !running &&
			(runningID == "" || !sp.StartDate.Before(sprints[runningID].StartDate)) {
			runningID = id
		}
	}
	made := map[string]bool{}
	for _, id := range ids {
		sp := sprints[id]
		name := cut(sp.Name, 100)
		if found, ok := have[strings.ToLower(name)]; ok && !made[strings.ToLower(name)] {
			st.Sprints[id] = importedSprint{ID: found, Reused: true}
			continue
		}
		if made[strings.ToLower(name)] {
			// another sprint of the other tool has the name, as those of different boards may
			name = cut(name, 100-len(id)-3) + " (" + id + ")"
		}

		state := "planned"
		var startedAt, completedAt any
		startDate, endDate := day(sp.StartDate), day(sp.EndDate)
		switch {
		case sp.State == thunderdome.ImportSprintClosed:
			state = "completed"
			started := sp.StartDate
			if started.IsZero() {
				started = sp.CompleteDate
			}
			if started.IsZero() {
				started = time.Now()
			}
			completed := sp.CompleteDate
			if completed.IsZero() {
				completed = sp.EndDate
			}
			if completed.IsZero() || completed.Before(started) {
				completed = started
			}
			startedAt, completedAt = started.UTC(), completed.UTC()
			startDate = day(started)
			if sp.EndDate.IsZero() || sp.EndDate.Before(started) {
				endDate = day(completed)
			}
		case sp.State == thunderdome.ImportSprintActive && id == runningID:
			state = "active"
			started := sp.StartDate
			if started.IsZero() {
				started = time.Now()
			}
			startedAt = started.UTC()
			startDate = day(started)
			if sp.EndDate.IsZero() || sp.EndDate.Before(started) {
				endDate = day(started.AddDate(0, 0, 14))
			}
		default:
			// a planned sprint has its dates only when it has both
			if startDate == "" || endDate == "" || sp.EndDate.Before(sp.StartDate) {
				startDate, endDate = "", ""
			}
		}

		var sprintID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_sprint (project_id, name, goal, start_date, end_date, started_at, completed_at,
				created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NULLIF($5, '')::date, $6, $7, $8) RETURNING id`,
			imp.ProjectID, name, sp.Goal, startDate, endDate, startedAt, completedAt, imp.UserID,
		).Scan(&sprintID); err != nil {
			return st, fmt.Errorf("create sprint: %w", err)
		}
		st.Sprints[id] = importedSprint{ID: sprintID, State: state}
		made[strings.ToLower(name)] = true
		have[strings.ToLower(name)] = sprintID
	}

	saved, err := json.Marshal(st)
	if err != nil {
		return st, fmt.Errorf("save import groups: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET structures = $2 WHERE id = $1`, imp.ID, saved); err != nil {
		return st, fmt.Errorf("save import groups: %w", err)
	}

	return st, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, numeric)

	return keys
}

// pickSprint is the sprint a work item is in: the one running, otherwise one planned, otherwise the last completed one
// when the item was finished, as an unfinished item is moved on when a sprint is completed. Nothing for an item that
// was in none.
func pickSprint(item thunderdome.ImportItem, st importStructures) string {
	var chosen *thunderdome.ImportSprint
	for _, state := range []string{thunderdome.ImportSprintActive, thunderdome.ImportSprintFuture} {
		for i := range item.Sprints {
			if item.Sprints[i].State != state {
				continue
			}
			// of those running, the one that stayed running here is where the item is
			if chosen == nil || st.Sprints[item.Sprints[i].ID].State == "active" {
				chosen = &item.Sprints[i]
			}
		}
		if chosen != nil {
			break
		}
	}
	if chosen == nil && item.StatusCategory == thunderdome.ItemCategoryDone {
		for i := range item.Sprints {
			if item.Sprints[i].State == thunderdome.ImportSprintClosed &&
				(chosen == nil || item.Sprints[i].CompleteDate.After(chosen.CompleteDate)) {
				chosen = &item.Sprints[i]
			}
		}
	}
	if chosen == nil {
		return ""
	}

	return st.Sprints[chosen.ID].ID
}

// pickRelease is the release a work item is in, which is one: the latest of those it is to be fixed in, and one with no
// date is later than those with
func pickRelease(item thunderdome.ImportItem, st importStructures) string {
	var chosen *thunderdome.ImportRelease
	for i := range item.Releases {
		r := &item.Releases[i]
		switch {
		case chosen == nil:
			chosen = r
		case chosen.ReleaseDate.IsZero():
		case r.ReleaseDate.IsZero() || !r.ReleaseDate.Before(chosen.ReleaseDate):
			chosen = r
		}
	}
	if chosen == nil {
		return ""
	}

	return st.Releases[chosen.ID]
}

// WriteImportSprintRecords records what was in the sprints an import made, as completing a sprint does, so that the
// figures of a completed sprint and its report are there: who was in it when it started, and when it was completed
// and whether they were done. The other tool doesn't say who was added after a sprint started, so those created
// before it started are taken as those in it then. An issue is done in a sprint when it was resolved by the time it
// was completed, otherwise in the last completed one it was in when nothing says when.
func (s *Service) WriteImportSprintRecords(ctx context.Context, imp thunderdome.ProjectImport) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("write sprint records: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var raw []byte
	if err := tx.QueryRowContext(ctx, `SELECT structures FROM thunderdome.project_import WHERE id = $1`, imp.ID).
		Scan(&raw); err != nil {
		return fmt.Errorf("write sprint records: %w", err)
	}
	if raw == nil {
		return nil
	}
	var st importStructures
	if err := json.Unmarshal(raw, &st); err != nil {
		return fmt.Errorf("read import groups: %w", err)
	}

	type member struct {
		itemID   string
		item     thunderdome.ImportItem
		category string
		parentID string
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT ii.item_id, ii.data - 'descriptionHtml' - 'comments', st.category, COALESCE(pi.parent_id::text, '')
		FROM thunderdome.project_import_item ii
		JOIN thunderdome.project_item pi ON pi.id = ii.item_id
		JOIN thunderdome.item_status st ON st.id = pi.status_id
		WHERE ii.import_id = $1 AND ii.state = 'created' AND ii.item_id IS NOT NULL`, imp.ID)
	if err != nil {
		return fmt.Errorf("get imported items: %w", err)
	}
	var members []member
	for rows.Next() {
		var m member
		var data []byte
		if err := rows.Scan(&m.itemID, &data, &m.category, &m.parentID); err != nil {
			_ = rows.Close()
			return fmt.Errorf("get imported items: %w", err)
		}
		if err := json.Unmarshal(data, &m.item); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read staged issue: %w", err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("get imported items: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("get imported items: %w", err)
	}

	// the parents of every item of the project, to know whose points are counted below them
	parents := map[string]string{}
	pr, err := tx.QueryContext(ctx,
		`SELECT id, COALESCE(parent_id::text, '') FROM thunderdome.project_item WHERE project_id = $1`, imp.ProjectID)
	if err != nil {
		return fmt.Errorf("get item parents: %w", err)
	}
	for pr.Next() {
		var id, parent string
		if err := pr.Scan(&id, &parent); err != nil {
			_ = pr.Close()
			return fmt.Errorf("get item parents: %w", err)
		}
		parents[id] = parent
	}
	if err := pr.Err(); err != nil {
		_ = pr.Close()
		return fmt.Errorf("get item parents: %w", err)
	}
	if err := pr.Close(); err != nil {
		return fmt.Errorf("get item parents: %w", err)
	}

	for jiraID, made := range st.Sprints {
		if made.Reused || made.State == "planned" || made.State == "" {
			continue
		}

		// those who were in the sprint, with the sprint as the other tool describes it
		var sprint thunderdome.ImportSprint
		var inside []member
		for _, m := range members {
			for _, sp := range m.item.Sprints {
				if sp.ID == jiraID {
					sprint = sp
					inside = append(inside, m)
					break
				}
			}
		}

		// an item's points are skipped when items under it in the sprint have some, so that work counts once
		points := map[string]float64{}
		for _, m := range inside {
			if pointsPattern.MatchString(m.item.StoryPoints) {
				if p, err := strconv.ParseFloat(m.item.StoryPoints, 64); err == nil {
					points[m.itemID] = p
				}
			}
		}
		covered := map[string]bool{}
		for id := range points {
			for parent, steps := parents[id], 0; parent != "" && !covered[parent] && steps < 1000; parent, steps = parents[parent], steps+1 {
				covered[parent] = true
			}
		}
		counted := func(id string) (value any, unestimated bool) {
			if covered[id] {
				return nil, false
			}
			if p, ok := points[id]; ok {
				return p, false
			}

			return nil, true
		}

		for _, m := range inside {
			value, unestimated := counted(m.itemID)
			atStart := !sprint.StartDate.IsZero() && !m.item.CreatedAt.After(sprint.StartDate)
			var startPoints any
			if atStart {
				startPoints = value
			}
			if made.State == "active" {
				if !atStart {
					continue
				}
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_start, start_points)
					VALUES ($1, $2, TRUE, $3)
					ON CONFLICT (sprint_id, item_id) DO UPDATE SET at_start = TRUE, start_points = EXCLUDED.start_points`,
					made.ID, m.itemID, startPoints); err != nil {
					return fmt.Errorf("record sprint start: %w", err)
				}
				continue
			}

			done := false
			if m.category == thunderdome.ItemCategoryDone {
				if m.item.ResolvedAt.IsZero() {
					// nothing says when, so it was done in the last sprint it was in
					last := sprint
					for _, sp := range m.item.Sprints {
						if sp.State == thunderdome.ImportSprintClosed && sp.CompleteDate.After(last.CompleteDate) {
							last = sp
						}
					}
					done = last.ID == sprint.ID
				} else {
					done = !m.item.ResolvedAt.After(sprint.CompleteDate.Add(time.Minute))
				}
			}
			category := m.category
			if m.category == thunderdome.ItemCategoryDone && !done {
				// it was finished later, so it was still being worked on when this sprint was completed
				category = thunderdome.ItemCategoryInProgress
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_start, start_points, at_end, end_points,
					end_unestimated, end_category, end_not_delivered)
				SELECT $1, $2, $3, $4, TRUE, $5, $6, $7, $7 = 'done' AND s.not_delivered
				FROM thunderdome.project_item i
				JOIN thunderdome.item_status s ON s.id = i.status_id
				WHERE i.id = $2
				ON CONFLICT (sprint_id, item_id) DO UPDATE SET at_start = EXCLUDED.at_start,
					start_points = EXCLUDED.start_points, at_end = TRUE, end_points = EXCLUDED.end_points,
					end_unestimated = EXCLUDED.end_unestimated, end_category = EXCLUDED.end_category,
					end_not_delivered = EXCLUDED.end_not_delivered`,
				made.ID, m.itemID, atStart, startPoints, value, unestimated, category); err != nil {
				return fmt.Errorf("record sprint completion: %w", err)
			}
		}
	}

	return tx.Commit()
}

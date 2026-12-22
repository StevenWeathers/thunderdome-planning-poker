package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ensureImportStructures makes the sprints and releases the staged issues are in, once for an import, joining those that
// have a name the project already uses. A project runs one sprint at a time, so only one that is running there can
// stay running here, and it isn't one when the project already has one.
func (s *Service) ensureImportStructures(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport,
) (itemimport.Structures, error) {
	st := itemimport.Structures{Sprints: map[string]itemimport.Sprint{}, Releases: map[string]string{}}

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

	existing := func(query string) (*itemimport.Names, error) {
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

		return itemimport.NewNames(found), rows.Err()
	}

	// releases
	have, err := existing(`SELECT id, name FROM thunderdome.project_release WHERE project_id = $1`)
	if err != nil {
		return st, fmt.Errorf("get releases: %w", err)
	}
	for _, id := range itemimport.SortedIDs(releases) {
		r := releases[id]
		name := itemimport.Cut(r.Name, thunderdome.ReleaseNameMaxLength)
		if found, ok := have.Find(name); ok {
			st.Releases[id] = found
			continue
		}
		var releaseID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_release (project_id, name, description, start_date, target_date, released_at,
				created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NULLIF($5, '')::date, $6, $7) RETURNING id`,
			imp.ProjectID, name, r.Description, itemimport.Day(r.StartDate), itemimport.Day(r.ReleaseDate), itemimport.ReleasedAt(r, time.Now()),
			imp.UserID,
		).Scan(&releaseID); err != nil {
			return st, fmt.Errorf("create release: %w", err)
		}
		st.Releases[id] = releaseID
		have.Made(name, releaseID)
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
	ids := itemimport.SortedIDs(sprints)
	runningID := itemimport.RunningSprint(sprints, running)
	for _, id := range ids {
		sp := sprints[id]
		joinID, name := have.Sprint(sp.Name, id)
		if joinID != "" {
			st.Sprints[id] = itemimport.Sprint{ID: joinID, Reused: true}
			continue
		}
		schedule := itemimport.ScheduleSprint(sp, id == runningID, time.Now())

		var sprintID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.project_sprint (project_id, name, goal, start_date, end_date, started_at, completed_at,
				created_by)
			VALUES ($1, $2, $3, NULLIF($4, '')::date, NULLIF($5, '')::date, $6, $7, $8) RETURNING id`,
			imp.ProjectID, name, sp.Goal, schedule.StartDate, schedule.EndDate, schedule.StartedAt, schedule.CompletedAt,
			imp.UserID,
		).Scan(&sprintID); err != nil {
			return st, fmt.Errorf("create sprint: %w", err)
		}
		st.Sprints[id] = itemimport.Sprint{ID: sprintID, State: schedule.State}
		have.Made(name, sprintID)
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

// WriteImportSprintRecords records what was in the sprints an import made, as itemimport.SprintRecords has it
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
	var st itemimport.Structures
	if err := json.Unmarshal(raw, &st); err != nil {
		return fmt.Errorf("read import groups: %w", err)
	}

	// first, as what goes in with a bet pitch is part of what the sprint held
	carried, err := followImportedPitches(ctx, tx, imp)
	if err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx,
		`SELECT ii.item_id, ii.data - 'descriptionHtml' - 'comments', st.category
		FROM thunderdome.project_import_item ii
		JOIN thunderdome.project_item pi ON pi.id = ii.item_id
		JOIN thunderdome.item_status st ON st.id = pi.status_id
		WHERE ii.import_id = $1 AND ii.state = 'created' AND ii.item_id IS NOT NULL`, imp.ID)
	if err != nil {
		return fmt.Errorf("get imported items: %w", err)
	}
	var members []itemimport.Member
	for rows.Next() {
		var m itemimport.Member
		var data []byte
		if err := rows.Scan(&m.ItemID, &data, &m.Category); err != nil {
			_ = rows.Close()
			return fmt.Errorf("get imported items: %w", err)
		}
		if err := json.Unmarshal(data, &m.Item); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read staged issue: %w", err)
		}
		m.Points = numericPoints(m.Item.StoryPoints)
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

	for sourceID, made := range st.Sprints {
		if made.Reused {
			continue
		}
		for _, r := range itemimport.SprintRecords(sourceID, made.State, members, parents) {
			if made.State == "active" {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_start, start_points)
					VALUES ($1, $2, TRUE, $3)
					ON CONFLICT (sprint_id, item_id) DO UPDATE SET at_start = TRUE, start_points = EXCLUDED.start_points`,
					made.ID, r.ItemID, r.StartPoints); err != nil {
					return fmt.Errorf("record sprint start: %w", err)
				}
				continue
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
				made.ID, r.ItemID, r.AtStart, r.StartPoints, r.EndPoints, r.Unestimated, r.Category); err != nil {
				return fmt.Errorf("record sprint completion: %w", err)
			}
		}
	}

	// what went into a running sprint with a pitch is part of what it started with
	for _, made := range st.Sprints {
		if made.Reused || made.State != "active" || !carried[made.ID] {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_sprint_item (sprint_id, item_id, at_start, start_points)
			SELECT $1, live.id, TRUE, live.points FROM (`+sprintMembers("$1")+`) live
			ON CONFLICT (sprint_id, item_id) DO NOTHING`,
			made.ID,
		); err != nil {
			return fmt.Errorf("record carried sprint items: %w", err)
		}
	}

	return tx.Commit()
}

// followImportedPitches takes the work under the pitches an import put into a sprint in with them, answering which
// sprints those are
func followImportedPitches(ctx context.Context, tx *sql.Tx, imp thunderdome.ProjectImport,
) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT i.id, i.sprint_id FROM thunderdome.project_import_item ii
		JOIN thunderdome.project_item i ON i.id = ii.item_id
		JOIN thunderdome.item_type t ON t.id = i.type_id AND t.is_pitch
		JOIN thunderdome.project_sprint sp ON sp.id = i.sprint_id AND sp.completed_at IS NULL
		WHERE ii.import_id = $1 AND ii.state = 'created'`, imp.ID)
	if err != nil {
		return nil, fmt.Errorf("get imported pitches: %w", err)
	}
	defer rows.Close()
	sprints := map[string]string{}
	for rows.Next() {
		var id, sprintID string
		if err := rows.Scan(&id, &sprintID); err != nil {
			return nil, fmt.Errorf("get imported pitches: %w", err)
		}
		sprints[id] = sprintID
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get imported pitches: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("get imported pitches: %w", err)
	}
	carried := map[string]bool{}
	for id, sprintID := range sprints {
		if err := followPitch(ctx, tx, imp.UserID, id, "", sprintID, true); err != nil {
			return nil, err
		}
		carried[sprintID] = true
	}

	return carried, nil
}

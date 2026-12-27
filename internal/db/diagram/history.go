package diagram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// drawing is a diagram's name and what is drawn, as it is kept
type drawing struct {
	name string
	data []byte
}

func (d drawing) decode() (thunderdome.DiagramData, error) {
	var data thunderdome.DiagramData
	if err := json.Unmarshal(d.data, &data); err != nil {
		return data, fmt.Errorf("decode diagram data error: %w", err)
	}

	return data, nil
}

func compare(before drawing, after drawing) (thunderdome.DiagramChanges, bool, error) {
	from, err := before.decode()
	if err != nil {
		return thunderdome.DiagramChanges{}, false, err
	}
	to, err := after.decode()
	if err != nil {
		return thunderdome.DiagramChanges{}, false, err
	}
	changes := thunderdome.CompareDiagrams(before.name, from, after.name, to)
	// shapes stacked in another order differ without anything being counted
	encodedFrom, _ := json.Marshal(from)
	encodedTo, _ := json.Marshal(to)

	return changes, changes.Renamed || string(encodedFrom) != string(encodedTo), nil
}

func addEntry(ctx context.Context, tx *sql.Tx, diagramID string, userID any, kind string, d drawing,
	changes thunderdome.DiagramChanges) error {
	encoded, err := json.Marshal(changes)
	if err != nil {
		return fmt.Errorf("encode diagram changes error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_history (diagram_id, kind, name, data, changes, created_by,
			started_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, clock_timestamp(), clock_timestamp())`,
		diagramID, kind, d.name, string(d.data), string(encoded), userID,
	); err != nil {
		return fmt.Errorf("add diagram history error: %w", err)
	}

	return nil
}

// record keeps a change in the diagram's history, within the transaction that made it and while it holds the diagram.
// One person's edits made close together are one entry. A change that removes something isn't folded into an entry
// that removed nothing, so that what was there can be got back.
func record(ctx context.Context, tx *sql.Tx, diagramID string, userID string, kind string, before drawing,
	after drawing) error {
	step, differs, err := compare(before, after)
	if err != nil || !differs {
		return err
	}

	var latest struct {
		id, kind, by string
		changes      []byte
		open         bool
	}
	err = tx.QueryRowContext(ctx,
		`SELECT id, kind, COALESCE(created_by::text, ''), changes,
			updated_at > clock_timestamp() - make_interval(secs => $2)
				AND started_at > clock_timestamp() - make_interval(secs => $3)
		FROM thunderdome.diagram_history WHERE diagram_id = $1 ORDER BY seq DESC LIMIT 1`,
		diagramID, thunderdome.DiagramHistoryQuiet.Seconds(), thunderdome.DiagramHistorySpan.Seconds(),
	).Scan(&latest.id, &latest.kind, &latest.by, &latest.changes, &latest.open)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// a diagram drawn before history was kept starts with how it was
		if err := addEntry(ctx, tx, diagramID, nil, thunderdome.DiagramHistoryBaseline, before,
			thunderdome.DiagramChanges{}); err != nil {
			return err
		}
	case err != nil:
		return fmt.Errorf("get diagram history error: %w", err)
	}

	var folded thunderdome.DiagramChanges
	if latest.id != "" {
		if err := json.Unmarshal(latest.changes, &folded); err != nil {
			return fmt.Errorf("decode diagram changes error: %w", err)
		}
	}
	if kind == thunderdome.DiagramHistoryEdited && latest.kind == kind && latest.by == userID && latest.open &&
		(step.Removed == 0 || folded.Removed > 0) {
		// the entry is measured from the one before it
		var base drawing
		if err := tx.QueryRowContext(ctx,
			`SELECT name, data FROM thunderdome.diagram_history WHERE diagram_id = $1 AND id <> $2
			ORDER BY seq DESC LIMIT 1`, diagramID, latest.id,
		).Scan(&base.name, &base.data); err != nil {
			return fmt.Errorf("get diagram history base error: %w", err)
		}
		changes, differs, err := compare(base, after)
		if err != nil {
			return err
		}
		if !differs {
			// everything the entry did was undone
			_, err = tx.ExecContext(ctx, `DELETE FROM thunderdome.diagram_history WHERE id = $1`, latest.id)
		} else {
			var encoded []byte
			if encoded, err = json.Marshal(changes); err == nil {
				_, err = tx.ExecContext(ctx,
					`UPDATE thunderdome.diagram_history
					SET name = $2, data = $3, changes = $4, updated_at = clock_timestamp() WHERE id = $1`,
					latest.id, after.name, string(after.data), string(encoded))
			}
		}
		if err != nil {
			return fmt.Errorf("change diagram history error: %w", err)
		}

		return nil
	}

	if err := addEntry(ctx, tx, diagramID, userID, kind, after, step); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_history WHERE diagram_id = $1 AND seq <= (
			SELECT seq FROM thunderdome.diagram_history WHERE diagram_id = $1 ORDER BY seq DESC OFFSET $2 LIMIT 1)`,
		diagramID, thunderdome.DiagramHistoryMax,
	); err != nil {
		return fmt.Errorf("trim diagram history error: %w", err)
	}

	return nil
}

// historyColumns selects the history of the diagram of the second parameter, of the owner of the first
func historyColumns(column string) string {
	return `h.id, h.kind, COALESCE(u.name, ''), h.started_at, h.updated_at, h.changes, h.name
		FROM thunderdome.diagram_history h
		JOIN thunderdome.diagram d ON d.id = h.diagram_id
		LEFT JOIN thunderdome.users u ON u.id = h.created_by
		WHERE d.` + column + ` = $1 AND d.id = $2`
}

func scanEntry(row interface{ Scan(dest ...any) error }, extra ...any) (*thunderdome.DiagramHistoryEntry, error) {
	e := &thunderdome.DiagramHistoryEntry{}
	var changes []byte
	dest := append(extra, &e.ID, &e.Kind, &e.CreatedBy, &e.StartedAt, &e.UpdatedAt, &changes, &e.Name)
	if err := row.Scan(dest...); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(changes, &e.Changes); err != nil {
		return nil, fmt.Errorf("decode diagram changes error: %w", err)
	}

	return e, nil
}

// ListDiagramHistory gets who changed a diagram and when, newest first, without what was drawn
func (s *Service) ListDiagramHistory(ctx context.Context, scope thunderdome.DiagramScope,
	diagramID string) ([]*thunderdome.DiagramHistoryEntry, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+historyColumns(column)+` ORDER BY h.seq DESC`, ownerID, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram history error: %w", err)
	}
	defer rows.Close()

	entries := make([]*thunderdome.DiagramHistoryEntry, 0)
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan diagram history error: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram history error: %w", err)
	}

	return entries, nil
}

// GetDiagramHistoryEntry gets an entry with the diagram as it left it
func (s *Service) GetDiagramHistoryEntry(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	entryID string) (*thunderdome.DiagramHistoryEntry, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	var data []byte
	e, err := scanEntry(s.DB.QueryRowContext(ctx,
		`SELECT h.data, `+historyColumns(column)+` AND h.id = $3`, ownerID, diagramID, entryID), &data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramHistoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get diagram history error: %w", err)
	}
	e.Data = &thunderdome.DiagramData{}
	if err := json.Unmarshal(data, e.Data); err != nil {
		return nil, fmt.Errorf("decode diagram data error: %w", err)
	}

	return e, nil
}

// restore draws the diagram as the query's row has it, as a change of its own
func (s *Service) restore(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, missing error,
	query string, from any) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("restore diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	before, err := lock(ctx, tx, scope, diagramID)
	if err != nil {
		return err
	}
	after := drawing{name: before.name}
	err = tx.QueryRowContext(ctx, query, diagramID, from).Scan(&after.data)
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	if err != nil {
		return fmt.Errorf("restore diagram error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.diagram SET data = $2, revision = revision + 1, updated_by = $3, updated_at = NOW()
		WHERE id = $1`, diagramID, string(after.data), userID,
	); err != nil {
		return fmt.Errorf("restore diagram error: %w", err)
	}
	if err := record(ctx, tx, diagramID, userID, thunderdome.DiagramHistoryRestored, before, after); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("restore diagram error: %w", err)
	}

	return nil
}

// RestoreDiagramHistory draws the diagram as an entry of its history left it
func (s *Service) RestoreDiagramHistory(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	entryID string) error {
	return s.restore(ctx, scope, diagramID, userID, thunderdome.ErrDiagramHistoryNotFound,
		`SELECT data FROM thunderdome.diagram_history WHERE diagram_id = $1 AND id = $2`, entryID)
}

// RestoreDiagramVersion draws the diagram as a published version has it
func (s *Service) RestoreDiagramVersion(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	version int) error {
	return s.restore(ctx, scope, diagramID, userID, thunderdome.ErrDiagramVersionNotFound,
		`SELECT data FROM thunderdome.diagram_version WHERE diagram_id = $1 AND version = $2`, version)
}

// GetViewableDiagramVersion gets a published version by the diagram's ID alone, wherever the diagram now is, when the
// viewer can see its owner. An empty viewer is a global admin.
func (s *Service) GetViewableDiagramVersion(ctx context.Context, viewerID string, diagramID string,
	version int) (*thunderdome.DiagramVersion, error) {
	v := &thunderdome.DiagramVersion{Data: &thunderdome.DiagramData{}}
	var data []byte
	err := s.DB.QueryRowContext(ctx,
		`SELECT `+locationColumns+`, v.data, v.version, v.name, v.note, v.created_at
		FROM thunderdome.diagram_version v
		JOIN thunderdome.diagram r ON r.id = v.diagram_id
		`+locationJoins+`
		WHERE r.id = $1 AND v.version = $2 AND `+viewable("$3"), diagramID, version, viewerID,
	).Scan(&v.ProjectID, &v.TeamID, &v.DepartmentID, &v.OrganizationID, &data, &v.Version, &v.Name, &v.Note, &v.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramVersionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get diagram version error: %w", err)
	}
	if err := json.Unmarshal(data, v.Data); err != nil {
		return nil, fmt.Errorf("decode diagram data error: %w", err)
	}

	return v, nil
}

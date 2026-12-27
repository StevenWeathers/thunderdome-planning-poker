// Package diagram stores the diagrams of projects, teams, departments and organizations.
package diagram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service is the data service of diagrams
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

const diagramColumns = `d.id, COALESCE(d.project_id::text, ''), COALESCE(d.team_id::text, ''),
		COALESCE(d.department_id::text, ''), COALESCE(d.organization_id::text, ''), COALESCE(d.created_by::text, ''),
		d.name, d.data, d.revision,
		COALESCE((SELECT MAX(v.version) FROM thunderdome.diagram_version v WHERE v.diagram_id = d.id), 0),
		d.created_at, d.updated_at, d.description,
		COALESCE((SELECT jsonb_agg(jsonb_build_object('id', l.id, 'name', l.name, 'color', l.color)
			ORDER BY lower(l.name), l.id)
			FROM thunderdome.diagram_label l JOIN thunderdome.diagram_label_link k ON k.label_id = l.id
			WHERE k.diagram_id = d.id), '[]'::jsonb)`

// diagramQuery selects the diagrams of the owner whose ID is the first parameter
func diagramQuery(column string) string {
	return `SELECT ` + diagramColumns + ` FROM thunderdome.diagram d WHERE d.` + column + ` = $1`
}

func scanDiagram(row interface{ Scan(dest ...any) error }) (*thunderdome.Diagram, error) {
	d := &thunderdome.Diagram{}
	var data, labels []byte
	if err := row.Scan(&d.ID, &d.ProjectID, &d.TeamID, &d.DepartmentID, &d.OrganizationID, &d.CreatedBy, &d.Name, &data, &d.Revision, &d.Version, &d.CreatedAt,
		&d.UpdatedAt, &d.Description, &labels); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &d.Data); err != nil {
		return nil, fmt.Errorf("decode diagram data error: %w", err)
	}
	if err := json.Unmarshal(labels, &d.Labels); err != nil {
		return nil, fmt.Errorf("decode diagram labels error: %w", err)
	}

	return d, nil
}

// ListDiagrams gets an owner's diagrams for a user, their favorites first and then the last changed first
func (s *Service) ListDiagrams(ctx context.Context, scope thunderdome.DiagramScope,
	userID string) ([]*thunderdome.Diagram, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	favorite, err := s.favorites(ctx, scope, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, diagramQuery(column)+` ORDER BY d.updated_at DESC, d.id`, ownerID)
	if err != nil {
		return nil, fmt.Errorf("list diagrams error: %w", err)
	}
	defer rows.Close()

	diagrams := make([]*thunderdome.Diagram, 0)
	for rows.Next() {
		d, err := scanDiagram(rows)
		if err != nil {
			return nil, fmt.Errorf("scan diagram error: %w", err)
		}
		d.Favorite = favorite[d.ID]
		diagrams = append(diagrams, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagrams error: %w", err)
	}
	slices.SortStableFunc(diagrams, func(a, b *thunderdome.Diagram) int {
		switch {
		case a.Favorite == b.Favorite:
			return 0
		case a.Favorite:
			return -1
		}
		return 1
	})

	return diagrams, nil
}

// GetDiagram gets one of an owner's diagrams
func (s *Service) GetDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) (*thunderdome.Diagram, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	d, err := scanDiagram(s.DB.QueryRowContext(ctx, diagramQuery(column)+` AND d.id = $2`, ownerID, diagramID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get diagram error: %w", err)
	}

	return d, nil
}

// CreateDiagram adds a diagram to an owner that has room for it
func (s *Service) CreateDiagram(ctx context.Context, scope thunderdome.DiagramScope, userID string, name string,
	data thunderdome.DiagramData) (*thunderdome.Diagram, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	id, err := insert(ctx, tx, scope, userID, name, data)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create diagram error: %w", err)
	}

	return s.GetDiagram(ctx, scope, id)
}

// insert adds a diagram, with the start of its history, to an owner that has room for it
func insert(ctx context.Context, tx *sql.Tx, scope thunderdome.DiagramScope, userID string, name string,
	data thunderdome.DiagramData) (string, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("encode diagram data error: %w", err)
	}

	var id string
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.diagram (`+column+`, name, data, created_by, updated_by)
		SELECT $1, $2, $3, $4, $4
		WHERE (SELECT COUNT(*) FROM thunderdome.diagram WHERE `+column+` = $1) < $5
		RETURNING id`,
		ownerID, name, string(encoded), userID, thunderdome.DiagramsMax,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrDiagramLimitReached
	}
	if err != nil {
		return "", fmt.Errorf("create diagram error: %w", err)
	}

	return id, addEntry(ctx, tx, id, userID, thunderdome.DiagramHistoryCreated, drawing{name: name, data: encoded},
		thunderdome.CompareDiagrams(name, thunderdome.DiagramData{}, name, data))
}

// lock holds a diagram of the owner until the transaction ends, giving it as it is
func lock(ctx context.Context, tx *sql.Tx, scope thunderdome.DiagramScope, diagramID string) (drawing, error) {
	var d drawing
	column, ownerID, err := owner(scope)
	if err != nil {
		return d, err
	}
	err = tx.QueryRowContext(ctx,
		`SELECT name, data FROM thunderdome.diagram WHERE `+column+` = $1 AND id = $2 FOR UPDATE`,
		ownerID, diagramID,
	).Scan(&d.name, &d.data)
	if errors.Is(err, sql.ErrNoRows) {
		return d, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return d, fmt.Errorf("change diagram error: %w", err)
	}

	return d, nil
}

// UpdateDiagram saves a diagram, unless it was saved since the revision the change started from
func (s *Service) UpdateDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, name string,
	data thunderdome.DiagramData, revision int) (*thunderdome.Diagram, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode diagram data error: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("update diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	before, err := lock(ctx, tx, scope, diagramID)
	if err != nil {
		return nil, err
	}
	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.diagram
		SET name = $3, data = $4, revision = revision + 1, updated_by = $5, updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2 AND revision = $6`,
		ownerID, diagramID, name, string(encoded), userID, revision,
	)
	if err != nil {
		return nil, fmt.Errorf("update diagram error: %w", err)
	}
	if changed, err := result.RowsAffected(); err != nil {
		return nil, fmt.Errorf("update diagram error: %w", err)
	} else if changed == 0 {
		return nil, thunderdome.ErrDiagramChanged
	}
	if err := record(ctx, tx, diagramID, userID, thunderdome.DiagramHistoryEdited, before,
		drawing{name: name, data: encoded}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("update diagram error: %w", err)
	}

	return s.GetDiagram(ctx, scope, diagramID)
}

// ApplyDiagramOps makes changes to a diagram as it is now, giving the revision it is left at. The diagram is locked as
// it is changed, so changes made at once, here or through another node, each build on the last.
func (s *Service) ApplyDiagramOps(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	ops []thunderdome.DiagramOp) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("change diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	before, err := lock(ctx, tx, scope, diagramID)
	if err != nil {
		return 0, err
	}
	data, err := before.decode()
	if err != nil {
		return 0, err
	}
	after := drawing{}
	if after.name, err = data.Apply(before.name, ops); err != nil {
		return 0, err
	}
	if after.data, err = json.Marshal(data); err != nil {
		return 0, fmt.Errorf("encode diagram data error: %w", err)
	}

	var revision int
	err = tx.QueryRowContext(ctx,
		`UPDATE thunderdome.diagram
		SET name = $2, data = $3, revision = revision + 1, updated_by = $4, updated_at = NOW()
		WHERE id = $1 RETURNING revision`,
		diagramID, after.name, string(after.data), userID,
	).Scan(&revision)
	if err != nil {
		return 0, fmt.Errorf("change diagram error: %w", err)
	}
	if err := record(ctx, tx, diagramID, userID, thunderdome.DiagramHistoryEdited, before, after); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("change diagram error: %w", err)
	}

	return revision, nil
}

// DeleteDiagram removes a diagram and its versions
func (s *Service) DeleteDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram WHERE `+column+` = $1 AND id = $2`, ownerID, diagramID)
	if err != nil {
		return fmt.Errorf("delete diagram error: %w", err)
	}
	if deleted, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("delete diagram error: %w", err)
	} else if deleted == 0 {
		return thunderdome.ErrDiagramNotFound
	}

	return nil
}

// PublishDiagram keeps the diagram as saved at the revision as its next version
func (s *Service) PublishDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string, note string,
	revision int) (int, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return 0, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("publish diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// locked so that two publishing at once get versions of their own
	var current int
	err = tx.QueryRowContext(ctx,
		`SELECT revision FROM thunderdome.diagram WHERE `+column+` = $1 AND id = $2 FOR UPDATE`,
		ownerID, diagramID,
	).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("publish diagram error: %w", err)
	}
	if current != revision {
		return 0, thunderdome.ErrDiagramChanged
	}

	var version int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.diagram_version (diagram_id, version, name, note, data, created_by)
		SELECT d.id, COALESCE(MAX(v.version), 0) + 1, d.name, $2, d.data, $3
		FROM thunderdome.diagram d
		LEFT JOIN thunderdome.diagram_version v ON v.diagram_id = d.id
		WHERE d.id = $1
		GROUP BY d.id
		HAVING COUNT(v.version) < $4
		RETURNING version`,
		diagramID, note, userID, thunderdome.DiagramVersionsMax,
	).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrDiagramVersionsReached
	}
	if err != nil {
		return 0, fmt.Errorf("publish diagram error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("publish diagram error: %w", err)
	}

	s.tellWatchers(ctx, thunderdome.NotificationTypeDiagramPublished, diagramID, userID,
		map[string]string{"version": strconv.Itoa(version)}, nil)

	return version, nil
}

// versionColumns selects the versions of the diagram of the second parameter, of the owner of the first
func versionColumns(column string) string {
	return `v.version, v.name, v.note, COALESCE(u.name, ''), v.created_at
		FROM thunderdome.diagram_version v
		JOIN thunderdome.diagram d ON d.id = v.diagram_id
		LEFT JOIN thunderdome.users u ON u.id = v.created_by
		WHERE d.` + column + ` = $1 AND d.id = $2`
}

// ListDiagramVersions gets a diagram's published versions, newest first, without what they draw
func (s *Service) ListDiagramVersions(ctx context.Context, scope thunderdome.DiagramScope,
	diagramID string) ([]*thunderdome.DiagramVersion, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	approvals, err := s.approvalStatuses(ctx, diagramID)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+versionColumns(column)+` ORDER BY v.version DESC`, ownerID, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram versions error: %w", err)
	}
	defer rows.Close()

	versions := make([]*thunderdome.DiagramVersion, 0)
	for rows.Next() {
		v := &thunderdome.DiagramVersion{}
		if err := rows.Scan(&v.Version, &v.Name, &v.Note, &v.CreatedBy, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan diagram version error: %w", err)
		}
		v.Approval = approvals[v.Version]
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram versions error: %w", err)
	}

	return versions, nil
}

// GetDiagramVersion gets a published version with what it draws
func (s *Service) GetDiagramVersion(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	version int) (*thunderdome.DiagramVersion, error) {
	column, ownerID, err := owner(scope)
	if err != nil {
		return nil, err
	}
	v := &thunderdome.DiagramVersion{Data: &thunderdome.DiagramData{}}
	var data []byte
	err = s.DB.QueryRowContext(ctx,
		`SELECT v.data, `+versionColumns(column)+` AND v.version = $3`, ownerID, diagramID, version,
	).Scan(&data, &v.Version, &v.Name, &v.Note, &v.CreatedBy, &v.CreatedAt)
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

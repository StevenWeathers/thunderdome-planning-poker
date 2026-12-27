package diagram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ownerTables are what each kind of owner is kept in
var ownerTables = map[string]string{
	"team_id":         "thunderdome.team",
	"department_id":   "thunderdome.organization_department",
	"organization_id": "thunderdome.organization",
}

// hold locks the owner until the transaction ends, so that two adding to it at once don't pass a limit
func hold(ctx context.Context, tx *sql.Tx, scope thunderdome.DiagramScope) error {
	column, ownerID, err := owner(scope)
	if err != nil {
		return err
	}
	table := ownerTables[column]
	if table == "" {
		table = "thunderdome.project"
	}
	var id string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM `+table+` WHERE id = $1 FOR NO KEY UPDATE`, ownerID,
	).Scan(&id); err != nil {
		return fmt.Errorf("lock diagram owner error: %w", err)
	}

	return nil
}

// openTarget locks an owner that diagrams can be put into. A project must not be archived, and have diagrams on.
func openTarget(ctx context.Context, tx *sql.Tx, scope thunderdome.DiagramScope) error {
	if scope.ProjectID == "" {
		err := hold(ctx, tx, scope)
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, thunderdome.ErrDiagramNotFound) {
			return thunderdome.ErrDiagramTargetInvalid
		}

		return err
	}
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT p.id FROM thunderdome.project p WHERE p.id = $1 AND p.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = p.id AND f.feature = $2)
		FOR NO KEY UPDATE`, scope.ProjectID, thunderdome.ProjectFeatureDiagrams,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrDiagramTargetInvalid
	}
	if err != nil {
		return fmt.Errorf("check diagram target project error: %w", err)
	}

	return nil
}

// repoint names the copies of a drawing's images made for another owner, saying how many shapes it changed. images
// holds each copy's ID by the original's.
func repoint(data *thunderdome.DiagramData, images map[string]string) int {
	changed := 0
	for i := range data.Nodes {
		if to := images[data.Nodes[i].Image]; to != "" {
			data.Nodes[i].Image = to
			changed++
		}
	}

	return changed
}

// commentImage matches the address of an image in a comment, whoever's it is
var commentImage = regexp.MustCompile(`(?i)/images/([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

// DiagramImages lists the images a diagram shows now, showed in a version or earlier state, or has in its comments
func (s *Service) DiagramImages(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
) ([]string, error) {
	if _, err := s.GetDiagram(ctx, scope, diagramID); err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT n->>'image' FROM (
			SELECT data FROM thunderdome.diagram WHERE id = $1
			UNION ALL SELECT data FROM thunderdome.diagram_version WHERE diagram_id = $1
			UNION ALL SELECT data FROM thunderdome.diagram_history WHERE diagram_id = $1
		) drawn, jsonb_array_elements(CASE WHEN jsonb_typeof(drawn.data->'nodes') = 'array'
			THEN drawn.data->'nodes' ELSE '[]'::jsonb END) n
		WHERE COALESCE(n->>'image', '') <> ''
		UNION ALL SELECT comment FROM thunderdome.diagram_comment WHERE diagram_id = $1`, diagramID)
	if err != nil {
		return nil, fmt.Errorf("list diagram images error: %w", err)
	}
	defer rows.Close()

	images := make([]string, 0)
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("scan diagram image error: %w", err)
		}
		// a row is a shape's image ID, or a comment's HTML
		if uuid.Validate(value) == nil {
			images = append(images, value)
			continue
		}
		for _, match := range commentImage.FindAllStringSubmatch(value, -1) {
			images = append(images, strings.ToLower(match[1]))
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list diagram images error: %w", err)
	}
	slices.Sort(images)

	return slices.Compact(images), nil
}

// CloneDiagram makes a new diagram from another's drawing as it is, or as a published version has it, for the same
// owner or another. Versions, history and work item attachments stay with the original. For another owner the shapes'
// links are removed, as they name things of the original's, and so are its labels. images names the copies of its
// images made for the other owner.
func (s *Service) CloneDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string, userID string,
	target thunderdome.DiagramScope, name string, version int, images map[string]string,
) (*thunderdome.Diagram, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("clone diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if target != scope {
		if err := openTarget(ctx, tx, target); err != nil {
			return nil, err
		}
	}
	source, err := lock(ctx, tx, scope, diagramID)
	if err != nil {
		return nil, err
	}
	if version != 0 {
		err := tx.QueryRowContext(ctx,
			`SELECT data FROM thunderdome.diagram_version WHERE diagram_id = $1 AND version = $2`,
			diagramID, version,
		).Scan(&source.data)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, thunderdome.ErrDiagramVersionNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get diagram version error: %w", err)
		}
	}
	data, err := source.decode()
	if err != nil {
		return nil, err
	}
	if target != scope {
		data.Unlink()
		repoint(&data, images)
	}
	id, err := insert(ctx, tx, target, userID, name, data)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.diagram SET description =
			(SELECT description FROM thunderdome.diagram WHERE id = $2) WHERE id = $1`, id, diagramID,
	); err != nil {
		return nil, fmt.Errorf("copy diagram description error: %w", err)
	}
	if target == scope {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.diagram_label_link (diagram_id, label_id)
			SELECT $1, label_id FROM thunderdome.diagram_label_link WHERE diagram_id = $2`, id, diagramID,
		); err != nil {
			return nil, fmt.Errorf("copy diagram labels error: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("clone diagram error: %w", err)
	}

	return s.GetDiagram(ctx, target, id)
}

// changeStored changes every drawing a query of a diagram's keeps, giving each a key to be written back by
func changeStored(ctx context.Context, tx *sql.Tx, diagramID string, read string, write string,
	change func(data *thunderdome.DiagramData) int) error {
	rows, err := tx.QueryContext(ctx, read, diagramID)
	if err != nil {
		return fmt.Errorf("list diagram drawings error: %w", err)
	}
	defer rows.Close()

	drawings := make(map[string]drawing)
	for rows.Next() {
		var key string
		var d drawing
		if err := rows.Scan(&key, &d.data); err != nil {
			return fmt.Errorf("scan diagram drawing error: %w", err)
		}
		drawings[key] = d
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list diagram drawings error: %w", err)
	}
	rows.Close()

	for key, d := range drawings {
		data, err := d.decode()
		if err != nil {
			return err
		}
		if change(&data) == 0 {
			continue
		}
		encoded, err := json.Marshal(data)
		if err != nil {
			return fmt.Errorf("encode diagram data error: %w", err)
		}
		if _, err := tx.ExecContext(ctx, write, diagramID, key, string(encoded)); err != nil {
			return fmt.Errorf("change diagram drawing error: %w", err)
		}
	}

	return nil
}

// moveCommentImages points the images in a diagram's comments at their copies, at the new owner's address
func moveCommentImages(ctx context.Context, tx *sql.Tx, diagramID string, images map[string]string) error {
	var address string
	if err := tx.QueryRowContext(ctx,
		`SELECT '/api/' || CASE
				WHEN d.project_id IS NOT NULL THEN 'projects/' || d.project_id
				WHEN d.team_id IS NOT NULL THEN 'teams/' || d.team_id || '/diagram-files'
				WHEN d.organization_id IS NOT NULL THEN 'organizations/' || d.organization_id || '/diagram-files'
				ELSE 'organizations/' || od.organization_id || '/departments/' || d.department_id || '/diagram-files'
			END || '/images/'
		FROM thunderdome.diagram d
		LEFT JOIN thunderdome.organization_department od ON od.id = d.department_id
		WHERE d.id = $1`, diagramID).Scan(&address); err != nil {
		return fmt.Errorf("move diagram comments error: %w", err)
	}
	for from, to := range images {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.diagram_comment
			SET comment = regexp_replace(comment, '/api/(projects|teams|organizations)/[^"<>]*?/images/' || $2, $3, 'gi')
			WHERE diagram_id = $1 AND strpos(comment, $2) > 0`, diagramID, from, address+to); err != nil {
			return fmt.Errorf("move diagram comment images error: %w", err)
		}
	}

	return nil
}

// MoveDiagram moves a diagram to another owner with its comments, versions and history. The shapes' links, in those
// too, its public link and its work item attachments are removed, as they are of the owner it leaves. Its labels are
// given by name in the target, made there when there is room for them. images names the copies of its images made for
// the target.
func (s *Service) MoveDiagram(ctx context.Context, scope thunderdome.DiagramScope, diagramID string,
	target thunderdome.DiagramScope, images map[string]string) error {
	column, _, err := owner(scope)
	if err != nil {
		return err
	}
	targetColumn, targetID, err := owner(target)
	if err != nil || scope == target {
		return thunderdome.ErrDiagramTargetInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("move diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := openTarget(ctx, tx, target); err != nil {
		return err
	}
	if _, err := lock(ctx, tx, scope, diagramID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.diagram WHERE `+targetColumn+` = $1`, targetID).Scan(&count); err != nil {
		return fmt.Errorf("count diagrams error: %w", err)
	}
	if count >= thunderdome.DiagramsMax {
		return thunderdome.ErrDiagramLimitReached
	}

	drawings := []struct{ read, write string }{
		{`SELECT id::text, data FROM thunderdome.diagram WHERE id = $1`,
			`UPDATE thunderdome.diagram SET data = $3 WHERE id = $1 AND id::text = $2`},
		{`SELECT version::text, data FROM thunderdome.diagram_version WHERE diagram_id = $1`,
			`UPDATE thunderdome.diagram_version SET data = $3 WHERE diagram_id = $1 AND version::text = $2`},
		{`SELECT id::text, data FROM thunderdome.diagram_history WHERE diagram_id = $1`,
			`UPDATE thunderdome.diagram_history SET data = $3 WHERE diagram_id = $1 AND id::text = $2`},
	}
	leave := func(data *thunderdome.DiagramData) int {
		return data.Unlink() + repoint(data, images)
	}
	for _, d := range drawings {
		if err := changeStored(ctx, tx, diagramID, d.read, d.write, leave); err != nil {
			return err
		}
	}

	// the target's labels of the same names, after making those it lacks
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_label (`+targetColumn+`, name, color)
		SELECT $2, l.name, l.color FROM thunderdome.diagram_label l
		JOIN thunderdome.diagram_label_link k ON k.label_id = l.id
		WHERE k.diagram_id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_label t
			WHERE t.`+targetColumn+` = $2 AND lower(t.name) = lower(l.name))
		ORDER BY lower(l.name)
		LIMIT GREATEST($3 - (SELECT COUNT(*) FROM thunderdome.diagram_label WHERE `+targetColumn+` = $2), 0)
		ON CONFLICT DO NOTHING`, diagramID, targetID, thunderdome.DiagramLabelsMax,
	); err != nil {
		return fmt.Errorf("make diagram labels error: %w", err)
	}
	for _, statement := range []string{
		`INSERT INTO thunderdome.diagram_label_link (diagram_id, label_id)
		SELECT $1, t.id FROM thunderdome.diagram_label t
		JOIN thunderdome.diagram_label l ON lower(l.name) = lower(t.name)
		JOIN thunderdome.diagram_label_link k ON k.label_id = l.id AND k.diagram_id = $1
		WHERE t.` + targetColumn + ` = $2
		ON CONFLICT DO NOTHING`,
		`DELETE FROM thunderdome.diagram_label_link k USING thunderdome.diagram_label l
		WHERE k.label_id = l.id AND k.diagram_id = $1 AND l.` + targetColumn + ` IS DISTINCT FROM $2`,
		// its public link ends, as the leaving owner's admins made it; a lock on sharing stays with it
		`UPDATE thunderdome.diagram SET ` + setOwner(column, targetColumn) + `, revision = revision + 1,
			updated_at = NOW(), share_token = NULL, share_version = NULL WHERE id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, statement, diagramID, targetID); err != nil {
			return fmt.Errorf("move diagram error: %w", err)
		}
	}
	// after it is at the target, whose address the comments are given
	if err := moveCommentImages(ctx, tx, diagramID, images); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.diagram_item_link WHERE diagram_id = $1`, diagramID); err != nil {
		return fmt.Errorf("remove diagram attachments error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("move diagram error: %w", err)
	}

	return nil
}

// setOwner is the assignment that gives a diagram to the owner of the second parameter
func setOwner(from string, to string) string {
	if from == to {
		return to + " = $2"
	}

	return from + " = NULL, " + to + " = $2"
}

// locationColumns say what owns the diagram `r`, with the department and organization above, which the addresses of a
// team and a department name
const locationColumns = `COALESCE(r.project_id::text, ''), COALESCE(r.team_id::text, ''),
	COALESCE(r.department_id::text, lt.department_id::text, ''),
	COALESCE(r.organization_id::text, lt.organization_id::text, lod.organization_id::text, '')`

// locationJoins are what locationColumns reads from
const locationJoins = `LEFT JOIN thunderdome.team lt ON lt.id = r.team_id
	LEFT JOIN thunderdome.organization_department lod ON lod.id = COALESCE(r.department_id, lt.department_id)`

// viewable is the condition that the viewer of the parameter can see the owner of the diagram `r`. An empty viewer is a
// global admin.
func viewable(param string) string {
	return "(" + param + "::text = '' OR " + notification.OwnerReader("NULLIF("+param+"::text, '')::uuid") + ")"
}

// FindDiagram says what owns a diagram now, when the viewer can see it. An empty viewer is a global admin.
func (s *Service) FindDiagram(ctx context.Context, viewerID string, diagramID string,
) (*thunderdome.DiagramLocation, error) {
	found := &thunderdome.DiagramLocation{}
	err := s.DB.QueryRowContext(ctx,
		`SELECT `+locationColumns+` FROM thunderdome.diagram r `+locationJoins+`
		WHERE r.id = $1 AND `+viewable("$2"), diagramID, viewerID,
	).Scan(&found.ProjectID, &found.TeamID, &found.DepartmentID, &found.OrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find diagram error: %w", err)
	}

	return found, nil
}

// DiagramlessProjects says which of the projects have diagrams turned off
func (s *Service) DiagramlessProjects(ctx context.Context, projectIDs []string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT project_id FROM thunderdome.project_disabled_feature WHERE feature = $1 AND project_id = ANY($2::uuid[])`,
		thunderdome.ProjectFeatureDiagrams, projectIDs)
	if err != nil {
		return nil, fmt.Errorf("list projects without diagrams error: %w", err)
	}
	defer rows.Close()

	found := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan project without diagrams error: %w", err)
		}
		found = append(found, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list projects without diagrams error: %w", err)
	}

	return found, nil
}

package diagram

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem/itemtransfer"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// openTarget locks a project that diagrams can be put into: not archived, and with diagrams on
func openTarget(ctx context.Context, tx *sql.Tx, projectID string) error {
	var id string
	err := tx.QueryRowContext(ctx,
		`SELECT p.id FROM thunderdome.project p WHERE p.id = $1 AND p.archived_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM thunderdome.project_disabled_feature f
				WHERE f.project_id = p.id AND f.feature = $2)
		FOR NO KEY UPDATE`, projectID, thunderdome.ProjectFeatureDiagrams,
	).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrDiagramTargetInvalid
	}
	if err != nil {
		return fmt.Errorf("check diagram target project error: %w", err)
	}

	return nil
}

// CloneDiagram makes a new diagram from another's drawing as it is, or as a published version has it, in the same
// project or another. Versions, history and work item attachments stay with the original. In another project the
// shapes' links are removed, as they name things of the original's, and so are its labels.
func (s *Service) CloneDiagram(ctx context.Context, projectID string, diagramID string, userID string,
	targetID string, name string, version int) (*thunderdome.Diagram, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("clone diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if targetID != projectID {
		if err := openTarget(ctx, tx, targetID); err != nil {
			return nil, err
		}
	}
	source, err := lock(ctx, tx, projectID, diagramID)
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
	if targetID != projectID {
		data.Unlink()
		if _, err := copyShapeImages(ctx, tx, projectID, targetID)(&data); err != nil {
			return nil, err
		}
	}
	id, err := insert(ctx, tx, targetID, userID, name, data)
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.diagram SET description =
			(SELECT description FROM thunderdome.diagram WHERE id = $2) WHERE id = $1`, id, diagramID,
	); err != nil {
		return nil, fmt.Errorf("copy diagram description error: %w", err)
	}
	if targetID == projectID {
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

	return s.GetDiagram(ctx, targetID, id)
}

// copyShapeImages gives the target project copies of the images a drawing's shapes show, pointing them there, one
// copy of each however many drawings show it. It says how many shapes it changed.
func copyShapeImages(ctx context.Context, tx *sql.Tx, projectID string,
	targetID string) func(data *thunderdome.DiagramData) (int, error) {
	copies := make(map[string]string)

	return func(data *thunderdome.DiagramData) (int, error) {
		changed := 0
		for i := range data.Nodes {
			image := data.Nodes[i].Image
			if image == "" {
				continue
			}
			copied, done := copies[image]
			if !done {
				var err error
				if copied, err = workitem.CopyImage(ctx, tx, projectID, targetID, image); err != nil {
					return changed, err
				}
				copies[image] = copied
			}
			data.Nodes[i].Image = copied
			changed++
		}

		return changed, nil
	}
}

// changeStored changes every drawing a query of a diagram's keeps, giving each a key to be written back by
func changeStored(ctx context.Context, tx *sql.Tx, diagramID string, read string, write string,
	change func(data *thunderdome.DiagramData) (int, error)) error {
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
	// closed before changing, as copying an image uses the transaction
	rows.Close()

	for key, d := range drawings {
		data, err := d.decode()
		if err != nil {
			return err
		}
		changed, err := change(&data)
		if err != nil {
			return err
		}
		if changed == 0 {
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

// moveCommentImages gives the target project copies of the images in a diagram's comments, and points them there
func moveCommentImages(ctx context.Context, tx *sql.Tx, diagramID string, projectID string, targetID string) error {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, comment FROM thunderdome.diagram_comment WHERE diagram_id = $1 AND strpos(comment, $2) > 0`,
		diagramID, "/api/projects/"+projectID+"/images/")
	if err != nil {
		return fmt.Errorf("list diagram comments error: %w", err)
	}
	defer rows.Close()

	comments := make(map[string]string)
	for rows.Next() {
		var id, content string
		if err := rows.Scan(&id, &content); err != nil {
			return fmt.Errorf("scan diagram comment error: %w", err)
		}
		comments[id] = content
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("list diagram comments error: %w", err)
	}
	rows.Close()

	images := itemtransfer.NewImages(projectID, targetID, func(imageID string) (string, error) {
		return workitem.CopyImage(ctx, tx, projectID, targetID, imageID)
	})
	for id, content := range comments {
		content, err := images.Rewrite(content)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.diagram_comment SET comment = $2 WHERE id = $1`, id, content,
		); err != nil {
			return fmt.Errorf("move diagram comment images error: %w", err)
		}
	}

	return nil
}

// MoveDiagram moves a diagram to another project with its comments, versions and history. The shapes' links, in those too, and
// its public link ends and its work item attachments are removed, as they are of the project it leaves. Its labels are given by name in the
// target, made there when there is room for them.
func (s *Service) MoveDiagram(ctx context.Context, projectID string, diagramID string, targetID string) error {
	if projectID == targetID {
		return thunderdome.ErrDiagramTargetInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("move diagram error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := openTarget(ctx, tx, targetID); err != nil {
		return err
	}
	if _, err := lock(ctx, tx, projectID, diagramID); err != nil {
		return err
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.diagram WHERE project_id = $1`, targetID).Scan(&count); err != nil {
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
	images := copyShapeImages(ctx, tx, projectID, targetID)
	leave := func(data *thunderdome.DiagramData) (int, error) {
		unlinked := data.Unlink()
		copied, err := images(data)

		return unlinked + copied, err
	}
	for _, d := range drawings {
		if err := changeStored(ctx, tx, diagramID, d.read, d.write, leave); err != nil {
			return err
		}
	}

	if err := moveCommentImages(ctx, tx, diagramID, projectID, targetID); err != nil {
		return err
	}

	// the target's labels of the same names, after making those it lacks
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.diagram_label (project_id, name, color)
		SELECT $2, l.name, l.color FROM thunderdome.diagram_label l
		JOIN thunderdome.diagram_label_link k ON k.label_id = l.id
		WHERE k.diagram_id = $1 AND NOT EXISTS (SELECT 1 FROM thunderdome.diagram_label t
			WHERE t.project_id = $2 AND lower(t.name) = lower(l.name))
		ORDER BY lower(l.name)
		LIMIT GREATEST($3 - (SELECT COUNT(*) FROM thunderdome.diagram_label WHERE project_id = $2), 0)
		ON CONFLICT DO NOTHING`, diagramID, targetID, thunderdome.DiagramLabelsMax,
	); err != nil {
		return fmt.Errorf("make diagram labels error: %w", err)
	}
	for _, statement := range []string{
		`INSERT INTO thunderdome.diagram_label_link (diagram_id, label_id)
		SELECT $1, t.id FROM thunderdome.diagram_label t
		JOIN thunderdome.diagram_label l ON lower(l.name) = lower(t.name)
		JOIN thunderdome.diagram_label_link k ON k.label_id = l.id AND k.diagram_id = $1
		WHERE t.project_id = $2
		ON CONFLICT DO NOTHING`,
		`DELETE FROM thunderdome.diagram_label_link k USING thunderdome.diagram_label l
		WHERE k.label_id = l.id AND k.diagram_id = $1 AND l.project_id <> $2`,
		// its public link ends, as the leaving project's admins made it; a lock on sharing stays with it
		`UPDATE thunderdome.diagram SET project_id = $2, revision = revision + 1, updated_at = NOW(),
			share_token = NULL, share_version = NULL WHERE id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, statement, diagramID, targetID); err != nil {
			return fmt.Errorf("move diagram error: %w", err)
		}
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

// FindDiagram gives the project a diagram is in now, when the viewer can open it. An empty viewer is a global admin.
func (s *Service) FindDiagram(ctx context.Context, viewerID string, diagramID string) (string, error) {
	var projectID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT project.id FROM thunderdome.diagram d
		JOIN thunderdome.project ON project.id = d.project_id
		WHERE d.id = $1 AND `+project.VisibleTo("$2"), diagramID, viewerID,
	).Scan(&projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrDiagramNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find diagram error: %w", err)
	}

	return projectID, nil
}

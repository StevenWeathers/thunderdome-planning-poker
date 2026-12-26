package sketchboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// PublishSketchboard keeps what is saved as a version that never changes, and gives its number. The revision is that of
// what the person was looking at.
func (s *Service) PublishSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string,
	note string, revision int,
) (int, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return 0, err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("publish sketchboard error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// held so that two publishing at once get versions of their own
	_, current, err := held(ctx, tx, column, ownerID, id)
	if err != nil {
		return 0, err
	}
	if current != revision {
		return 0, thunderdome.ErrSketchboardChanged
	}

	var version int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.sketchboard_version (sketchboard_id, version, name, note, data, created_by)
		SELECT s.id, COALESCE((SELECT MAX(version) FROM thunderdome.sketchboard_version v
				WHERE v.sketchboard_id = s.id), 0) + 1, s.name, $2,
			jsonb_build_object('background', s.background, 'elements', COALESCE((SELECT jsonb_agg(e.data
				ORDER BY e.position, e.id) FROM thunderdome.sketchboard_element e WHERE e.sketchboard_id = s.id), '[]')), $3
		FROM thunderdome.sketchboard s
		WHERE s.id = $1
			AND (SELECT COUNT(*) FROM thunderdome.sketchboard_version v WHERE v.sketchboard_id = s.id) < $4
		RETURNING version`,
		id, note, userID, thunderdome.SketchboardVersionsMax,
	).Scan(&version)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrSketchboardVersionsReached
	}
	if err != nil {
		return 0, fmt.Errorf("publish sketchboard error: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("publish sketchboard error: %w", err)
	}

	s.tellWatchers(ctx, thunderdome.NotificationTypeSketchboardPublished, id, userID,
		map[string]string{"version": strconv.Itoa(version)}, nil)

	return version, nil
}

const versionColumns = `v.version, v.name, v.note, COALESCE(u.name, ''), v.created_at`

const versionFrom = `
	FROM thunderdome.sketchboard_version v
	JOIN thunderdome.sketchboard s ON s.id = v.sketchboard_id
	LEFT JOIN thunderdome.users u ON u.id = v.created_by
	WHERE s.`

// ListSketchboardVersions gets a board's published versions, newest first, without what they draw
func (s *Service) ListSketchboardVersions(ctx context.Context, scope thunderdome.SketchboardScope, id string,
) ([]*thunderdome.SketchboardVersion, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+versionColumns+versionFrom+column+` = $1 AND s.id = $2 ORDER BY v.version DESC`, ownerID, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard versions error: %w", err)
	}
	defer rows.Close()

	versions := make([]*thunderdome.SketchboardVersion, 0)
	for rows.Next() {
		v := &thunderdome.SketchboardVersion{}
		if err := rows.Scan(&v.Version, &v.Name, &v.Note, &v.CreatedBy, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan sketchboard version error: %w", err)
		}
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboard versions error: %w", err)
	}

	statuses, err := s.approvalStatuses(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, v := range versions {
		v.ApprovalStatus = statuses[v.Version]
	}

	return versions, nil
}

// GetSketchboardVersion gets a published version with what it draws
func (s *Service) GetSketchboardVersion(ctx context.Context, scope thunderdome.SketchboardScope, id string, version int,
) (*thunderdome.SketchboardVersion, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}
	v := &thunderdome.SketchboardVersion{Content: &thunderdome.SketchboardContent{}}
	var data []byte
	err = s.DB.QueryRowContext(ctx,
		`SELECT v.data, `+versionColumns+versionFrom+column+` = $1 AND s.id = $2 AND v.version = $3`,
		ownerID, id, version,
	).Scan(&data, &v.Version, &v.Name, &v.Note, &v.CreatedBy, &v.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardVersionNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sketchboard version error: %w", err)
	}
	if err := json.Unmarshal(data, v.Content); err != nil {
		return nil, fmt.Errorf("decode sketchboard version error: %w", err)
	}

	return v, nil
}

// RestoreSketchboardVersion makes a board what a published version has
func (s *Service) RestoreSketchboardVersion(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, version int,
) (*thunderdome.SketchboardRestored, error) {
	return s.restore(ctx, scope, id, userID,
		func(tx *sql.Tx, _ string) (map[string]*thunderdome.SketchElement, string, error) {
			var data []byte
			err := tx.QueryRowContext(ctx,
				`SELECT data FROM thunderdome.sketchboard_version WHERE sketchboard_id = $1 AND version = $2`,
				id, version).Scan(&data)
			if errors.Is(err, sql.ErrNoRows) {
				return nil, "", thunderdome.ErrSketchboardVersionNotFound
			}
			if err != nil {
				return nil, "", fmt.Errorf("get sketchboard version error: %w", err)
			}
			var content thunderdome.SketchboardContent
			if err := json.Unmarshal(data, &content); err != nil {
				return nil, "", fmt.Errorf("decode sketchboard version error: %w", err)
			}
			elements := make(map[string]*thunderdome.SketchElement, len(content.Elements))
			for _, element := range content.Elements {
				elements[element.ID] = element
			}

			return elements, content.Background, nil
		})
}

// SketchboardImages are the pictures a board shows, or showed in its history and versions
func (s *Service) SketchboardImages(ctx context.Context, id string) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT data->>'image' FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1 AND data ? 'image'
		UNION SELECT p.value->>'image' FROM thunderdome.sketchboard_history h CROSS JOIN LATERAL jsonb_each(h.previous) p
			WHERE h.sketchboard_id = $1 AND p.value ? 'image'
		UNION SELECT e->>'image' FROM thunderdome.sketchboard_version v
			CROSS JOIN LATERAL jsonb_array_elements(v.data->'elements') e WHERE v.sketchboard_id = $1 AND e ? 'image'
		UNION SELECT m[1] FROM thunderdome.sketchboard_comment c
			CROSS JOIN LATERAL regexp_matches(c.comment, '/sketchboards/[0-9a-f-]+/images/([0-9a-f-]{36})', 'g') m
			WHERE c.sketchboard_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("list sketchboard pictures error: %w", err)
	}
	defer rows.Close()

	images := make([]string, 0)
	for rows.Next() {
		var image string
		if err := rows.Scan(&image); err != nil {
			return nil, fmt.Errorf("scan sketchboard picture error: %w", err)
		}
		images = append(images, image)
	}

	return images, rows.Err()
}

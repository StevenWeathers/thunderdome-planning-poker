// Package sketchboard stores the sketchboards of projects, teams, departments and organizations.
package sketchboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// Service is the PostgreSQL implementation of the sketchboard data service
type Service struct {
	DB     *sql.DB
	Logger *otelzap.Logger
}

// scopeColumn is the sketchboard column holding the owner, and the owner's ID
func scopeColumn(scope thunderdome.SketchboardScope) (string, string, error) {
	switch {
	case scope.ProjectID != "":
		return "project_id", scope.ProjectID, nil
	case scope.TeamID != "":
		return "team_id", scope.TeamID, nil
	case scope.DepartmentID != "":
		return "department_id", scope.DepartmentID, nil
	case scope.OrganizationID != "":
		return "organization_id", scope.OrganizationID, nil
	}

	return "", "", thunderdome.ErrSketchboardNotFound
}

const columns = `s.id, s.name, s.description, COALESCE(s.project_id::text, ''), COALESCE(s.team_id::text, ''),
	COALESCE(s.department_id::text, ''), COALESCE(s.organization_id::text, ''), s.revision,
	s.element_count, s.background,
	COALESCE(s.created_by::text, ''), s.created_at, s.updated_at`

// pattern is what ILIKE looks for, nothing when nothing is searched for
func pattern(search string) string {
	if search == "" {
		return ""
	}

	return "%" + escaped.Replace(search) + "%"
}

func scan(row interface{ Scan(dest ...any) error }, more ...any) (*thunderdome.Sketchboard, error) {
	b := &thunderdome.Sketchboard{}
	if err := row.Scan(append([]any{&b.ID, &b.Name, &b.Description, &b.ProjectID, &b.TeamID, &b.DepartmentID,
		&b.OrganizationID, &b.Revision, &b.ElementCount, &b.Background, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt},
		more...)...); err != nil {
		return nil, err
	}

	return b, nil
}

// escaped is text to be looked for as it is written
var escaped = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListSketchboards gets the sketchboards of an owner, the last changed first, without their elements. With a search only
// those whose name, description or writing hold it.
func (s *Service) ListSketchboards(ctx context.Context, scope thunderdome.SketchboardScope, userID string, search string,
) ([]*thunderdome.Sketchboard, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+columns+`,
			EXISTS (SELECT 1 FROM thunderdome.sketchboard_favorite f WHERE f.sketchboard_id = s.id AND f.user_id = $2),
			(SELECT COALESCE(json_agg(bl.label_id), '[]') FROM thunderdome.sketchboard_board_label bl
				WHERE bl.sketchboard_id = s.id)
		FROM thunderdome.sketchboard s
		WHERE s.`+column+` = $1 AND ($3 = '' OR s.name ILIKE $3 OR s.description ILIKE $3 OR EXISTS (
			SELECT 1 FROM thunderdome.sketchboard_element e WHERE e.sketchboard_id = s.id AND e.data->>'text' ILIKE $3))
		ORDER BY s.updated_at DESC, s.id`,
		ownerID, userID, pattern(search),
	)
	if err != nil {
		return nil, fmt.Errorf("list sketchboards error: %w", err)
	}
	defer rows.Close()

	boards := make([]*thunderdome.Sketchboard, 0)
	for rows.Next() {
		var favorite bool
		var labels []byte
		board, err := scan(rows, &favorite, &labels)
		if err != nil {
			return nil, fmt.Errorf("scan sketchboard error: %w", err)
		}
		board.Favorite = favorite
		if err := json.Unmarshal(labels, &board.Labels); err != nil {
			return nil, fmt.Errorf("decode sketchboard labels error: %w", err)
		}
		boards = append(boards, board)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sketchboards error: %w", err)
	}

	return boards, nil
}

// GetSketchboard gets one of an owner's sketchboards with its elements, back to front, the first ones only when a
// limit above zero is given
func (s *Service) GetSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, limit int,
) (*thunderdome.Sketchboard, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	board, err := scan(s.DB.QueryRowContext(ctx,
		`SELECT `+columns+` FROM thunderdome.sketchboard s WHERE s.`+column+` = $1 AND s.id = $2`, ownerID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get sketchboard error: %w", err)
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT data FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1
		ORDER BY position, id LIMIT NULLIF($2::int, 0)`, id, limit)
	if err != nil {
		return nil, fmt.Errorf("get sketchboard elements error: %w", err)
	}
	defer rows.Close()

	board.Elements = make([]*thunderdome.SketchElement, 0)
	for rows.Next() {
		var data []byte
		element := &thunderdome.SketchElement{}
		if err := rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("scan sketchboard element error: %w", err)
		}
		if err := json.Unmarshal(data, element); err != nil {
			return nil, fmt.Errorf("decode sketchboard element error: %w", err)
		}
		board.Elements = append(board.Elements, element)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get sketchboard elements error: %w", err)
	}

	return board, nil
}

// room holds an owner's sketchboards until the commit, so two made at once can't both take the last place, and says
// whether there is a place
func room(ctx context.Context, tx *sql.Tx, column string, ownerID string) error {
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"sketchboard:"+ownerID); err != nil {
		return fmt.Errorf("sketchboard lock error: %w", err)
	}
	var count int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM thunderdome.sketchboard WHERE `+column+` = $1`, ownerID,
	).Scan(&count); err != nil {
		return fmt.Errorf("count sketchboards error: %w", err)
	}
	if count >= thunderdome.SketchboardsMax {
		return thunderdome.ErrSketchboardLimitReached
	}

	return nil
}

// CreateSketchboard adds a sketchboard to an owner that has room for it. The input must be normalized, and what is to be
// on it from the start must be elements that could be saved.
func (s *Service) CreateSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, userID string,
	input thunderdome.SketchboardInput, content thunderdome.SketchboardContent,
) (*thunderdome.Sketchboard, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return nil, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("create sketchboard error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := room(ctx, tx, column, ownerID); err != nil {
		return nil, err
	}

	var id string
	if err := tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.sketchboard (`+column+`, name, description, background, element_count, created_by,
			updated_by) VALUES ($1, $2, $3, $5, $6, $4, $4) RETURNING id`,
		ownerID, input.Name, input.Description, userID, content.Background, len(content.Elements),
	).Scan(&id); err != nil {
		return nil, fmt.Errorf("create sketchboard error: %w", err)
	}
	if err := upsert(ctx, tx, id, content.Elements); err != nil {
		return nil, err
	}
	// there is nothing before a board's start to go back to
	if err := record(ctx, tx, id, userID, thunderdome.SketchboardHistoryCreated, "{}", 0, nil); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create sketchboard error: %w", err)
	}

	return s.GetSketchboard(ctx, scope, id, 0)
}

// UpdateSketchboard replaces the name and description of a sketchboard. The input must be normalized.
func (s *Service) UpdateSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string, userID string,
	input thunderdome.SketchboardInput,
) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.sketchboard SET name = $3, description = $4, updated_by = $5, updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2`,
		ownerID, id, input.Name, input.Description, userID,
	)
	if err != nil {
		return fmt.Errorf("update sketchboard error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrSketchboardNotFound, err)
	}

	return nil
}

// DeleteSketchboard removes a sketchboard and its elements
func (s *Service) DeleteSketchboard(ctx context.Context, scope thunderdome.SketchboardScope, id string) error {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return err
	}

	result, err := s.DB.ExecContext(ctx,
		`DELETE FROM thunderdome.sketchboard WHERE `+column+` = $1 AND id = $2`, ownerID, id)
	if err != nil {
		return fmt.Errorf("delete sketchboard error: %w", err)
	}
	if count, err := result.RowsAffected(); err != nil || count == 0 {
		return errors.Join(thunderdome.ErrSketchboardNotFound, err)
	}

	return nil
}

// SaveSketchboardElements makes a change to a sketchboard's elements and gives its new revision. The change must be
// valid. Where two people change one element, the later save is what stays.
func (s *Service) SaveSketchboardElements(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, change thunderdome.SketchboardChange,
) (int, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return 0, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("save sketchboard error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// also holds the board until the commit, so saves made at once are counted one after another
	var revision int
	err = tx.QueryRowContext(ctx,
		`UPDATE thunderdome.sketchboard SET revision = revision + 1, updated_by = $3, updated_at = NOW()
		WHERE `+column+` = $1 AND id = $2 RETURNING revision`, ownerID, id, userID).Scan(&revision)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, thunderdome.ErrSketchboardNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("save sketchboard error: %w", err)
	}

	previous, removed, err := earlier(ctx, tx, id, change)
	if err != nil {
		return 0, err
	}
	if len(change.Remove) > 0 {
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1 AND id = ANY($2)`,
			id, change.Remove); err != nil {
			return 0, fmt.Errorf("remove sketchboard elements error: %w", err)
		}
	}
	if err := upsert(ctx, tx, id, change.Upsert); err != nil {
		return 0, err
	}

	var count int
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.sketchboard SET element_count =
			(SELECT COUNT(*) FROM thunderdome.sketchboard_element WHERE sketchboard_id = $1)
		WHERE id = $1 RETURNING element_count`, id,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count sketchboard elements error: %w", err)
	}
	if count > thunderdome.SketchboardMaxElements {
		return 0, thunderdome.ErrSketchboardFull
	}
	if err := record(ctx, tx, id, userID, thunderdome.SketchboardHistoryEdited, previous, removed, nil); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("save sketchboard error: %w", err)
	}

	return revision, nil
}

// upsert writes elements of a sketchboard, whole
func upsert(ctx context.Context, tx *sql.Tx, id string, elements []*thunderdome.SketchElement) error {
	if len(elements) == 0 {
		return nil
	}
	encoded, err := json.Marshal(elements)
	if err != nil {
		return fmt.Errorf("encode sketchboard elements error: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO thunderdome.sketchboard_element (sketchboard_id, id, position, data)
		SELECT $1, e->>'id', (e->>'z')::int, e FROM jsonb_array_elements($2::jsonb) e
		ON CONFLICT (sketchboard_id, id) DO UPDATE SET position = EXCLUDED.position, data = EXCLUDED.data`,
		id, string(encoded)); err != nil {
		return fmt.Errorf("save sketchboard elements error: %w", err)
	}

	return nil
}

// SetSketchboardBackground colors the canvas, and gives the revision that makes
func (s *Service) SetSketchboardBackground(ctx context.Context, scope thunderdome.SketchboardScope, id string,
	userID string, background string,
) (int, error) {
	column, ownerID, err := scopeColumn(scope)
	if err != nil {
		return 0, err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("set sketchboard background error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	before, _, err := held(ctx, tx, column, ownerID, id)
	if err != nil {
		return 0, err
	}
	var revision int
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.sketchboard SET background = $2, revision = revision + 1, updated_by = $3, updated_at = NOW()
		WHERE id = $1 RETURNING revision`, id, background, userID,
	).Scan(&revision); err != nil {
		return 0, fmt.Errorf("set sketchboard background error: %w", err)
	}
	if before != background {
		if err := record(ctx, tx, id, userID, thunderdome.SketchboardHistoryEdited, "{}", 0, &before); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("set sketchboard background error: %w", err)
	}

	return revision, nil
}

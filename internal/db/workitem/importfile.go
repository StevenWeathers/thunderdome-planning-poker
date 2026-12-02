package workitem

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// stagedFiles is how many files a staged issue has, which is none for one staged without the list
const stagedFiles = `(CASE WHEN jsonb_typeof(data->'attachments') = 'array' THEN jsonb_array_length(data->'attachments') ELSE 0 END)`

// StartImportFiles has an import whose issues are all written go on to copy their files, and reports whether there
// are any to copy. It is the one that has asked for them in its mapping.
func (s *Service) StartImportFiles(ctx context.Context, imp thunderdome.ProjectImport) (bool, error) {
	if imp.Mapping == nil || !imp.Mapping.IncludeAttachments {
		return false, nil
	}

	var copying bool
	err := s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project_import SET attempts = 0, updated_at = NOW(),
			copying_files = EXISTS (
				SELECT 1 FROM thunderdome.project_import_item
				WHERE import_id = $1 AND state = 'created' AND NOT files_done AND item_id IS NOT NULL
					AND `+stagedFiles+` > 0)
		WHERE id = $1 AND state = 'running' RETURNING copying_files`, imp.ID).Scan(&copying)
	if errors.Is(err, sql.ErrNoRows) {
		return false, thunderdome.ErrImportState
	} else if err != nil {
		return false, fmt.Errorf("start import files: %w", err)
	}

	return copying, nil
}

// NextImportFiles returns the next written issues whose files are still to be copied
func (s *Service) NextImportFiles(ctx context.Context, imp thunderdome.ProjectImport, limit int) ([]thunderdome.ImportFiles, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT source_key, item_id, data->'attachments' FROM thunderdome.project_import_item
		WHERE import_id = $1 AND state = 'created' AND NOT files_done AND item_id IS NOT NULL
			AND `+stagedFiles+` > 0
		ORDER BY position LIMIT $2`, imp.ID, limit)
	if err != nil {
		return nil, fmt.Errorf("get import files: %w", err)
	}
	defer func() { _ = rows.Close() }()

	files := make([]thunderdome.ImportFiles, 0)
	for rows.Next() {
		var f thunderdome.ImportFiles
		var raw []byte
		if err := rows.Scan(&f.SourceKey, &f.ItemID, &raw); err != nil {
			return nil, fmt.Errorf("get import files: %w", err)
		}
		if err := json.Unmarshal(raw, &f.Attachments); err != nil {
			return nil, fmt.Errorf("read import files: %w", err)
		}
		files = append(files, f)
	}

	return files, rows.Err()
}

// AddImportedAttachment attaches a file copied from another tool to a work item that an import made. The person who
// attached it there becomes its author when the mapping matched them to a user, otherwise they are named. A file that
// was copied before is left as it is, reported by false.
func (s *Service) AddImportedAttachment(ctx context.Context, imp thunderdome.ProjectImport, itemID string,
	source thunderdome.ImportAttachment, file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (bool, error) {
	copied := &copiedAttachment{externalID: source.ID, createdAt: source.CreatedAt}
	userID := ""
	if source.Author != nil {
		if imp.Mapping != nil {
			userID = imp.Mapping.People[source.Author.Key()]
		}
		if userID == "" {
			copied.author = cut(source.Author.Name, 200)
		}
	}

	_, existed, err := s.addAttachment(ctx, imp.ProjectID, itemID, userID, file, maxTotalBytes, copied)

	return !existed, err
}

// FinishImportFiles records that the files of an issue are dealt with, and how
func (s *Service) FinishImportFiles(ctx context.Context, imp thunderdome.ProjectImport, sourceKey string,
	copied int, skipped int, failed int,
) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("finish import files: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import_item SET files_done = true
		WHERE import_id = $1 AND source_key = $2 AND NOT files_done`, imp.ID, sourceKey); err != nil {
		return fmt.Errorf("finish import files: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET files_copied = files_copied + $2, files_skipped = files_skipped + $3,
			files_failed = files_failed + $4, attempts = 0, updated_at = NOW() WHERE id = $1`,
		imp.ID, copied, skipped, failed); err != nil {
		return fmt.Errorf("finish import files: %w", err)
	}

	return tx.Commit()
}

// GiveUpImportFiles ends the copying of files that can't go on, counting those not copied as failed
func (s *Service) GiveUpImportFiles(ctx context.Context, imp thunderdome.ProjectImport) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("give up import files: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var left int
	if err := tx.QueryRowContext(ctx,
		`WITH done AS (
			UPDATE thunderdome.project_import_item SET files_done = true
			WHERE import_id = $1 AND state = 'created' AND NOT files_done AND item_id IS NOT NULL
				AND `+stagedFiles+` > 0
			RETURNING `+stagedFiles+` AS files)
		SELECT COALESCE(SUM(files), 0) FROM done`, imp.ID).Scan(&left); err != nil {
		return fmt.Errorf("give up import files: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET files_failed = files_failed + $2, updated_at = NOW() WHERE id = $1`,
		imp.ID, left); err != nil {
		return fmt.Errorf("give up import files: %w", err)
	}

	return tx.Commit()
}

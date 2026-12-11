package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const importColumns = `id, project_id, user_id, COALESCE(connection_id::text, ''), provider, base_url, container_key, state,
	reason, cursor, scanned, summary, mapping, start_number, attempts, created_at, updated_at, copying_files`

func scanImport(row scanner) (thunderdome.ProjectImport, error) {
	var imp thunderdome.ProjectImport
	var summary, mapping []byte
	err := row.Scan(&imp.ID, &imp.ProjectID, &imp.UserID, &imp.ConnectionID, &imp.Provider, &imp.BaseURL,
		&imp.ContainerKey, &imp.State, &imp.Reason, &imp.Cursor, &imp.Scanned, &summary, &mapping, &imp.StartNumber, &imp.Attempts,
		&imp.CreatedAt, &imp.UpdatedAt, &imp.CopyingFiles)
	if errors.Is(err, sql.ErrNoRows) {
		return imp, thunderdome.ErrImportNotFound
	} else if err != nil {
		return imp, err
	}
	if summary != nil {
		imp.Summary = &thunderdome.ImportSummary{}
		if err := json.Unmarshal(summary, imp.Summary); err != nil {
			return imp, fmt.Errorf("read import summary: %w", err)
		}
	}

	if mapping != nil {
		imp.Mapping = &thunderdome.ImportMapping{}
		if err := json.Unmarshal(mapping, imp.Mapping); err != nil {
			return imp, fmt.Errorf("read import mapping: %w", err)
		}
	}

	return imp, nil
}

// CreateImport starts an import in the scanning state. A project has one import at a time.
func (s *Service) CreateImport(ctx context.Context, imp thunderdome.ProjectImport) (thunderdome.ProjectImport, error) {
	row := s.DB.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_import (project_id, user_id, connection_id, provider, base_url, container_key, state)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, 'scanning')
		RETURNING `+importColumns,
		imp.ProjectID, imp.UserID, imp.ConnectionID, imp.Provider, imp.BaseURL, imp.ContainerKey)
	created, err := scanImport(row)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return created, thunderdome.ErrImportActive
	} else if err != nil {
		return created, fmt.Errorf("create import: %w", err)
	}

	return created, nil
}

// GetImport returns an import of the project
func (s *Service) GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error) {
	imp, err := scanImport(s.DB.QueryRowContext(ctx,
		`SELECT `+importColumns+` FROM thunderdome.project_import WHERE project_id = $1 AND id = $2`,
		projectID, importID))
	if err != nil && !errors.Is(err, thunderdome.ErrImportNotFound) {
		return imp, fmt.Errorf("get import: %w", err)
	}
	if err != nil {
		return imp, err
	}

	if imp.State == thunderdome.ImportStateRunning || imp.State == thunderdome.ImportStateDone ||
		imp.State == thunderdome.ImportStateFailed {
		progress := &thunderdome.ImportProgress{}
		if err := s.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FILTER (WHERE state = 'pending'),
				COUNT(*) FILTER (WHERE state = 'created'),
				COUNT(*) FILTER (WHERE state = 'skipped'),
				COUNT(*) FILTER (WHERE state = 'failed')
			FROM thunderdome.project_import_item WHERE import_id = $1`, importID,
		).Scan(&progress.Pending, &progress.Created, &progress.Skipped, &progress.Failed); err != nil {
			return imp, fmt.Errorf("get import progress: %w", err)
		}
		if err := s.DB.QueryRowContext(ctx,
			`SELECT files_copied, files_skipped, files_failed FROM thunderdome.project_import WHERE id = $1`, importID,
		).Scan(&progress.FilesCopied, &progress.FilesSkipped, &progress.FilesFailed); err != nil {
			return imp, fmt.Errorf("get import file progress: %w", err)
		}
		progress.CopyingFiles = imp.CopyingFiles && imp.State == thunderdome.ImportStateRunning
		imp.Progress = progress
	}

	return imp, nil
}

// StartImportRun sets an import whose issues are read and whose mapping is chosen to writing work items. Numbers the
// issues had in the other tool above the project's own are kept, so the project is moved past them now and
// no number is issued twice.
func (s *Service) StartImportRun(ctx context.Context, projectID string, importID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start import run: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var state string
	var hasMapping bool
	err = tx.QueryRowContext(ctx,
		`SELECT state, mapping IS NOT NULL FROM thunderdome.project_import
		WHERE project_id = $1 AND id = $2 FOR UPDATE`, projectID, importID).Scan(&state, &hasMapping)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ErrImportNotFound
	} else if err != nil {
		return fmt.Errorf("start import run: %w", err)
	}
	if state != thunderdome.ImportStateReady || !hasMapping {
		return thunderdome.ErrImportState
	}

	// the project's numbers are given out one at a time under this lock
	var last int
	if err := tx.QueryRowContext(ctx,
		`SELECT last_item_number FROM thunderdome.project WHERE id = $1 FOR UPDATE`, projectID).Scan(&last); err != nil {
		return fmt.Errorf("start import run: %w", err)
	}
	var highest sql.NullInt64
	if err := tx.QueryRowContext(ctx,
		`SELECT MAX(n) FROM (
			SELECT (regexp_match(source_key, '[-#]([0-9]{1,9})$'))[1]::bigint AS n
			FROM thunderdome.project_import_item WHERE import_id = $1
		) numbers WHERE n <= $2`, importID, thunderdome.ImportMaxKeptNumber).Scan(&highest); err != nil {
		return fmt.Errorf("start import run: %w", err)
	}
	if highest.Valid && int(highest.Int64) > last {
		if _, err := tx.ExecContext(ctx,
			`UPDATE thunderdome.project SET last_item_number = $2 WHERE id = $1`, projectID, highest.Int64); err != nil {
			return fmt.Errorf("start import run: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET state = 'running', start_number = $2, attempts = 0, run_after = NOW(),
			lease_until = NULL, updated_at = NOW() WHERE id = $1`, importID, last); err != nil {
		return fmt.Errorf("start import run: %w", err)
	}

	return tx.Commit()
}

// FinishImport ends an import whose issues are all written
func (s *Service) FinishImport(ctx context.Context, importID string) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET state = 'done', copying_files = false, lease_until = NULL, attempts = 0, updated_at = NOW()
		WHERE id = $1 AND state = 'running'`, importID)
	if err != nil {
		return fmt.Errorf("finish import: %w", err)
	}

	return nil
}

// ClaimImport takes the next import that has something to do, or whose run was abandoned, for the length of the lease.
// Instances sharing the database never claim the same one.
func (s *Service) ClaimImport(ctx context.Context, lease time.Duration) (thunderdome.ProjectImport, bool, error) {
	imp, err := scanImport(s.DB.QueryRowContext(ctx,
		`UPDATE thunderdome.project_import SET attempts = attempts + 1,
				lease_until = NOW() + make_interval(secs => $1), updated_at = NOW()
			WHERE id = (
				SELECT id FROM thunderdome.project_import
				WHERE state IN ('scanning', 'running') AND run_after <= NOW() AND (lease_until IS NULL OR lease_until < NOW())
					-- an archived project's imports wait, and go on when it is restored
					AND NOT EXISTS (SELECT 1 FROM thunderdome.project p
						WHERE p.id = project_import.project_id AND p.archived_at IS NOT NULL)
				ORDER BY run_after
				FOR UPDATE SKIP LOCKED
				LIMIT 1
			)
			RETURNING `+importColumns,
		lease.Seconds()))
	if errors.Is(err, thunderdome.ErrImportNotFound) {
		return imp, false, nil
	} else if err != nil {
		return imp, false, fmt.Errorf("claim import: %w", err)
	}

	return imp, true, nil
}

// AddScanned stores a page of what the scan found and where to go on from, and gives the claim a fresh start. It
// reports how many issues are stored altogether. Issues stored before are left as they were, so a page read twice
// does no harm.
func (s *Service) AddScanned(ctx context.Context, importID string, items []thunderdome.ImportItem, cursor string,
) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("add scanned: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var position int
	if err := tx.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(position), -1) + 1 FROM thunderdome.project_import_item WHERE import_id = $1`, importID,
	).Scan(&position); err != nil {
		return 0, fmt.Errorf("add scanned: %w", err)
	}
	for _, item := range items {
		data, err := json.Marshal(item)
		if err != nil {
			return 0, fmt.Errorf("add scanned: %w", err)
		}
		result, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_import_item (import_id, position, source_key, data)
			VALUES ($1, $2, $3, $4) ON CONFLICT (import_id, source_key) DO NOTHING`,
			importID, position, item.Key, data)
		if err != nil {
			return 0, fmt.Errorf("add scanned: %w", err)
		}
		if n, _ := result.RowsAffected(); n > 0 {
			position++
		}
	}

	var total int
	if err := tx.QueryRowContext(ctx,
		`UPDATE thunderdome.project_import SET cursor = $2, attempts = 0,
			scanned = (SELECT COUNT(*) FROM thunderdome.project_import_item WHERE import_id = $1), updated_at = NOW()
		WHERE id = $1 AND state = 'scanning' RETURNING scanned`, importID, cursor,
	).Scan(&total); errors.Is(err, sql.ErrNoRows) {
		// cancelled while it was read, so nothing of it is kept
		return 0, thunderdome.ErrImportState
	} else if err != nil {
		return 0, fmt.Errorf("add scanned: %w", err)
	}

	return total, tx.Commit()
}

// ScannedForSummary returns the staged issues without their descriptions, which a summary has no use for
func (s *Service) ScannedForSummary(ctx context.Context, importID string) ([]thunderdome.ImportItem, error) {
	rows, err := s.DB.QueryContext(ctx,
		`SELECT data - 'descriptionHtml' - 'descriptionImagesHtml' - 'comments' FROM thunderdome.project_import_item WHERE import_id = $1 ORDER BY position`,
		importID)
	if err != nil {
		return nil, fmt.Errorf("get scanned: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]thunderdome.ImportItem, 0)
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, fmt.Errorf("get scanned: %w", err)
		}
		var item thunderdome.ImportItem
		if err := json.Unmarshal(data, &item); err != nil {
			return nil, fmt.Errorf("get scanned: %w", err)
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

// FinishScan records what the scan found and makes the import ready to be looked at
func (s *Service) FinishScan(ctx context.Context, importID string, summary thunderdome.ImportSummary) error {
	data, err := json.Marshal(summary)
	if err != nil {
		return fmt.Errorf("finish scan: %w", err)
	}
	_, err = s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET state = 'ready', summary = $2, lease_until = NULL, attempts = 0,
			updated_at = NOW() WHERE id = $1 AND state = 'scanning'`, importID, data)
	if err != nil {
		return fmt.Errorf("finish scan: %w", err)
	}

	return nil
}

// ReleaseImport gives up the claim, so that the import is looked at again after the wait
func (s *Service) ReleaseImport(ctx context.Context, importID string, wait time.Duration) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET lease_until = NULL, run_after = NOW() + make_interval(secs => $2),
			updated_at = NOW() WHERE id = $1`, importID, wait.Seconds())
	if err != nil {
		return fmt.Errorf("release import: %w", err)
	}

	return nil
}

// FailImport ends an import that can't go on, keeping what was staged so that the reason can be looked at
func (s *Service) FailImport(ctx context.Context, importID string, reason string) error {
	_, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET state = 'failed', reason = $2, lease_until = NULL, updated_at = NOW()
		WHERE id = $1 AND state IN ('scanning', 'running')`, importID, reason)
	if err != nil {
		return fmt.Errorf("fail import: %w", err)
	}

	return nil
}

// CancelImport ends an import that hasn't finished, freeing the project for another and dropping what was staged
func (s *Service) CancelImport(ctx context.Context, projectID string, importID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("cancel import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET state = 'cancelled', lease_until = NULL, updated_at = NOW()
		WHERE project_id = $1 AND id = $2 AND state IN ('scanning', 'ready', 'running')`, projectID, importID)
	if err != nil {
		return fmt.Errorf("cancel import: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.project_import WHERE project_id = $1 AND id = $2)`,
			projectID, importID).Scan(&exists); err != nil {
			return fmt.Errorf("cancel import: %w", err)
		}
		if !exists {
			return thunderdome.ErrImportNotFound
		}
		return thunderdome.ErrImportState
	}
	// the issues staged are only kept for an import that may go on
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM thunderdome.project_import_item WHERE import_id = $1 AND state = 'pending'`, importID); err != nil {
		return fmt.Errorf("cancel import: %w", err)
	}

	return tx.Commit()
}

// SaveImportMapping keeps what was chosen for an import whose issues are read and which hasn't been started
func (s *Service) SaveImportMapping(ctx context.Context, projectID string, importID string,
	mapping thunderdome.ImportMapping,
) error {
	data, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("save import mapping: %w", err)
	}
	result, err := s.DB.ExecContext(ctx,
		`UPDATE thunderdome.project_import SET mapping = $3, updated_at = NOW()
		WHERE project_id = $1 AND id = $2 AND state = 'ready'`, projectID, importID, data)
	if err != nil {
		return fmt.Errorf("save import mapping: %w", err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		if _, err := s.GetImport(ctx, projectID, importID); err != nil {
			return err
		}
		return thunderdome.ErrImportState
	}

	return nil
}

// CurrentImport returns the import the project is busy with, otherwise the latest one that ended, so that a person
// who left can come back to it. thunderdome.ErrImportNotFound is returned for a project that has had none.
func (s *Service) CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error) {
	var importID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.project_import WHERE project_id = $1
		ORDER BY (state IN ('scanning', 'ready', 'running')) DESC, created_at DESC LIMIT 1`, projectID).Scan(&importID)
	if errors.Is(err, sql.ErrNoRows) {
		return thunderdome.ProjectImport{}, thunderdome.ErrImportNotFound
	} else if err != nil {
		return thunderdome.ProjectImport{}, fmt.Errorf("get current import: %w", err)
	}

	return s.GetImport(ctx, projectID, importID)
}

// CreateStagedImport starts an import whose issues are already read, from a file, so that it is ready to be looked at
// at once. The issues and the import are stored together, as the import would otherwise be taken for one to read.
func (s *Service) CreateStagedImport(ctx context.Context, imp thunderdome.ProjectImport, items []thunderdome.ImportItem,
	summary thunderdome.ImportSummary,
) (thunderdome.ProjectImport, error) {
	var created thunderdome.ProjectImport
	data, err := json.Marshal(summary)
	if err != nil {
		return created, fmt.Errorf("create staged import: %w", err)
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return created, fmt.Errorf("create staged import: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	created, err = scanImport(tx.QueryRowContext(ctx,
		`INSERT INTO thunderdome.project_import (project_id, user_id, provider, base_url, container_key, state, summary, scanned)
		VALUES ($1, $2, $3, $4, $5, 'ready', $6, $7)
		RETURNING `+importColumns,
		imp.ProjectID, imp.UserID, imp.Provider, imp.BaseURL, imp.ContainerKey, data, len(items)))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return created, thunderdome.ErrImportActive
	} else if err != nil {
		return created, fmt.Errorf("create staged import: %w", err)
	}

	for position, item := range items {
		raw, err := json.Marshal(item)
		if err != nil {
			return created, fmt.Errorf("create staged import: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.project_import_item (import_id, position, source_key, data) VALUES ($1, $2, $3, $4)`,
			created.ID, position, item.Key, raw); err != nil {
			return created, fmt.Errorf("create staged import: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return created, fmt.Errorf("create staged import: %w", err)
	}

	return created, nil
}

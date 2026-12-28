package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/storage"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const testAttachmentTables = `FROM thunderdome.test_case_attachment a
	LEFT JOIN thunderdome.users u ON u.id = a.created_by`

const testAttachmentColumns = `a.id, a.case_id, a.name, a.content_type, a.size, a.created_at, u.id,
	COALESCE(u.name, ''), COALESCE(u.email, ''), COALESCE(u.avatar, ''), COALESCE(u.picture, ''), ''`

// ensureTestCase checks that the case is one of the project's
func ensureTestCase(ctx context.Context, q querier, projectID string, caseID string) error {
	var found bool
	if err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.test_case WHERE project_id = $1 AND id = $2)`, projectID, caseID,
	).Scan(&found); err != nil {
		return fmt.Errorf("find test case error: %w", err)
	}
	if !found {
		return thunderdome.ErrTestCaseNotFound
	}

	return nil
}

// reviseTestCase marks that what a tester reads of a case has changed, as its files have
func reviseTestCase(ctx context.Context, tx *sql.Tx, projectID string, caseID string) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE thunderdome.test_case SET revision = revision + 1, updated_at = NOW() WHERE project_id = $1 AND id = $2`,
		projectID, caseID,
	); err != nil {
		return fmt.Errorf("revise test case error: %w", err)
	}

	return nil
}

// ListTestCaseAttachments gets a test case's files, oldest first, and how many bytes the project's attachments take up
func (s *Service) ListTestCaseAttachments(ctx context.Context, projectID string, caseID string,
) ([]*thunderdome.ItemAttachment, int64, error) {
	if err := ensureTestCase(ctx, s.DB, projectID, caseID); err != nil {
		return nil, 0, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testAttachmentColumns+` `+testAttachmentTables+` WHERE a.case_id = $1 AND a.result_id IS NULL AND a.removed_at IS NULL ORDER BY a.created_at, a.id`,
		caseID)
	if err != nil {
		return nil, 0, fmt.Errorf("list test case attachments error: %w", err)
	}
	defer rows.Close()

	attachments := make([]*thunderdome.ItemAttachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan test case attachment error: %w", err)
		}
		attachments = append(attachments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list test case attachments error: %w", err)
	}

	used, err := wiki.ProjectAttachmentsSize(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}

	return attachments, used, nil
}

// CreateTestCaseAttachment attaches a file that has been checked to a test case, unless the project's attachments
// would then take up more than maxTotalBytes
func (s *Service) CreateTestCaseAttachment(ctx context.Context, projectID string, caseID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (*thunderdome.ItemAttachment, error) {
	// a case that isn't there is found out before the file is kept
	if err := ensureTestCase(ctx, s.DB, projectID, caseID); err != nil {
		return nil, err
	}

	return s.keepTestAttachment(ctx, projectID, userID, file, maxTotalBytes,
		func(tx *sql.Tx) (string, string, error) {
			return caseID, "", ensureTestCase(ctx, tx, projectID, caseID)
		})
}

// resultCase is the case a result of an open run is for
func resultCase(ctx context.Context, q querier, projectID string, runID string, resultID string) (string, error) {
	if err := ensureOpenRun(ctx, q, projectID, runID); err != nil {
		return "", err
	}
	var caseID string
	err := q.QueryRowContext(ctx,
		`SELECT case_id FROM thunderdome.test_result WHERE project_id = $1 AND run_id = $2 AND id = $3`,
		projectID, runID, resultID,
	).Scan(&caseID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrTestResultNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find test result error: %w", err)
	}

	return caseID, nil
}

// CreateTestResultAttachment attaches a file to a result of an open run
func (s *Service) CreateTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string,
	userID string, file thunderdome.ItemAttachmentFile, maxTotalBytes int64,
) (*thunderdome.ItemAttachment, error) {
	if _, err := resultCase(ctx, s.DB, projectID, runID, resultID); err != nil {
		return nil, err
	}

	return s.keepTestAttachment(ctx, projectID, userID, file, maxTotalBytes,
		func(tx *sql.Tx) (string, string, error) {
			caseID, err := resultCase(ctx, tx, projectID, runID, resultID)

			return caseID, resultID, err
		})
}

// keepTestAttachment keeps a file for the case, and result if any, that owner finds under the project's lock
func (s *Service) keepTestAttachment(ctx context.Context, projectID string, userID string,
	file thunderdome.ItemAttachmentFile, maxTotalBytes int64, owner func(tx *sql.Tx) (string, string, error),
) (*thunderdome.ItemAttachment, error) {
	backend := s.Storage.ActiveBackend()
	if backend == nil {
		return nil, thunderdome.ErrAttachmentsUnavailable
	}
	key, err := storage.NewKey(storage.KindTestAttachment)
	if err != nil {
		return nil, err
	}
	if err := backend.Put(ctx, key, file.ContentType, file.Data); err != nil {
		return nil, fmt.Errorf("keep test case attachment error: %w", err)
	}

	var id string
	err = s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		caseID, resultID, err := owner(tx)
		if err != nil {
			return err
		}
		// the project lock keeps simultaneous uploads from passing the total together
		if err := wiki.PruneProjectFiles(ctx, tx, projectID); err != nil {
			return err
		}
		total, err := wiki.ProjectAttachmentsSize(ctx, tx, projectID)
		if err != nil {
			return err
		}
		if total+int64(len(file.Data)) > maxTotalBytes {
			return thunderdome.ErrAttachmentQuotaReached
		}
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.test_case_attachment
				(project_id, case_id, created_by, name, content_type, size, storage, storage_key, result_id)
			VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5, $6, $7, $8, NULLIF($9, '')::uuid) RETURNING id`,
			projectID, caseID, userID, file.Name, file.ContentType, len(file.Data), backend.Name(), key, resultID,
		).Scan(&id); err != nil {
			return fmt.Errorf("create test case attachment error: %w", err)
		}

		if resultID != "" {
			return nil
		}

		return reviseTestCase(ctx, tx, projectID, caseID)
	})
	if err != nil {
		s.forgetAttachment(ctx, backend, key)
		return nil, err
	}

	a, err := scanAttachment(s.DB.QueryRowContext(ctx,
		`SELECT `+testAttachmentColumns+` `+testAttachmentTables+` WHERE a.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("get test case attachment error: %w", err)
	}

	return a, nil
}

// GetTestCaseAttachment gets one of a test case's files with its bytes
func (s *Service) GetTestCaseAttachment(ctx context.Context, projectID string, caseID string, attachmentID string,
) (*thunderdome.ItemAttachment, []byte, error) {
	var place, key string
	a, err := scanAttachment(s.DB.QueryRowContext(ctx,
		`SELECT `+testAttachmentColumns+`, a.storage, a.storage_key `+testAttachmentTables+`
		WHERE a.id = $1 AND a.case_id = $2 AND a.project_id = $3`, attachmentID, caseID, projectID), &place, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("get test case attachment error: %w", err)
	}

	data, err := s.readAttachment(ctx, place, key)
	if err != nil {
		return nil, nil, err
	}

	return a, data, nil
}

// readAttachment reads the bytes of an attachment from where they are kept
func (s *Service) readAttachment(ctx context.Context, place string, key string) ([]byte, error) {
	backend, err := s.Storage.Backend(place)
	if err != nil {
		return nil, fmt.Errorf("read attachment error: %w", err)
	}
	data, err := backend.Get(ctx, key, thunderdome.ItemAttachmentCeilingBytes)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, thunderdome.ErrAttachmentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read attachment error: %w", err)
	}

	return data, nil
}

// DeleteTestCaseAttachment removes a file from a test case, which only who attached it and project admins may do
func (s *Service) DeleteTestCaseAttachment(ctx context.Context, projectID string, caseID string, attachmentID string,
	userID string, isAdmin bool,
) error {
	var place, key string
	err := s.changeItems(ctx, projectID, func(tx *sql.Tx) error {
		var createdBy sql.NullString
		var ofResult, shown, closed bool
		err := tx.QueryRowContext(ctx,
			`SELECT a.created_by, a.storage, a.storage_key, a.result_id IS NOT NULL,
				EXISTS (SELECT 1 FROM thunderdome.test_result_file f WHERE f.attachment_id = a.id),
				EXISTS (SELECT 1 FROM thunderdome.test_result tr JOIN thunderdome.test_run r ON r.id = tr.run_id
					WHERE tr.id = a.result_id AND r.closed_at IS NOT NULL)
			FROM thunderdome.test_case_attachment a
			WHERE a.id = $1 AND a.case_id = $2 AND a.project_id = $3 AND a.removed_at IS NULL`,
			attachmentID, caseID, projectID,
		).Scan(&createdBy, &place, &key, &ofResult, &shown, &closed)
		if errors.Is(err, sql.ErrNoRows) {
			return thunderdome.ErrAttachmentNotFound
		}
		if err != nil {
			return fmt.Errorf("find test case attachment error: %w", err)
		}
		if !isAdmin && createdBy.String != userID {
			return thunderdome.ErrAttachmentForbidden
		}
		if closed {
			return thunderdome.ErrTestRunClosed
		}
		change := `DELETE FROM thunderdome.test_case_attachment WHERE id = $1 AND project_id = $2`
		if shown {
			// its bytes stay, for the results that show it
			change = `UPDATE thunderdome.test_case_attachment SET removed_at = NOW() WHERE id = $1 AND project_id = $2`
			key = ""
		}
		if _, err := tx.ExecContext(ctx, change, attachmentID, projectID); err != nil {
			return fmt.Errorf("delete test case attachment error: %w", err)
		}
		if ofResult {
			return nil
		}

		return reviseTestCase(ctx, tx, projectID, caseID)
	})
	if err != nil || key == "" {
		return err
	}

	// nothing points to the file now, if it can't be removed here the sweep removes it
	if backend, err := s.Storage.Backend(place); err == nil {
		s.forgetAttachment(ctx, backend, key)
	}

	return nil
}

// resultAttachmentCase is the case of a result, after checking that the attachment named, if any, is the result's own
func (s *Service) resultAttachmentCase(ctx context.Context, projectID string, runID string, resultID string,
	attachmentID string,
) (string, error) {
	var caseID string
	err := s.DB.QueryRowContext(ctx,
		`SELECT case_id FROM thunderdome.test_result WHERE project_id = $1 AND run_id = $2 AND id = $3`,
		projectID, runID, resultID,
	).Scan(&caseID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", thunderdome.ErrTestResultNotFound
	}
	if err != nil {
		return "", fmt.Errorf("find test result error: %w", err)
	}
	if attachmentID == "" {
		return caseID, nil
	}
	var found bool
	if err := s.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.test_case_attachment WHERE id = $1 AND result_id = $2)`,
		attachmentID, resultID,
	).Scan(&found); err != nil {
		return "", fmt.Errorf("find test result attachment error: %w", err)
	}
	if !found {
		return "", thunderdome.ErrAttachmentNotFound
	}

	return caseID, nil
}

// ListTestResultAttachments gets a result's own files, oldest first, and how many bytes the project's attachments
// take up
func (s *Service) ListTestResultAttachments(ctx context.Context, projectID string, runID string, resultID string,
) ([]*thunderdome.ItemAttachment, int64, error) {
	if _, err := s.resultAttachmentCase(ctx, projectID, runID, resultID, ""); err != nil {
		return nil, 0, err
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT `+testAttachmentColumns+` `+testAttachmentTables+` WHERE a.result_id = $1 ORDER BY a.created_at, a.id`,
		resultID)
	if err != nil {
		return nil, 0, fmt.Errorf("list test result attachments error: %w", err)
	}
	defer rows.Close()

	attachments := make([]*thunderdome.ItemAttachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan test result attachment error: %w", err)
		}
		attachments = append(attachments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("list test result attachments error: %w", err)
	}

	used, err := wiki.ProjectAttachmentsSize(ctx, s.DB, projectID)
	if err != nil {
		return nil, 0, err
	}

	return attachments, used, nil
}

// GetTestResultAttachment gets one of a result's own files with its bytes
func (s *Service) GetTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string,
	attachmentID string,
) (*thunderdome.ItemAttachment, []byte, error) {
	caseID, err := s.resultAttachmentCase(ctx, projectID, runID, resultID, attachmentID)
	if err != nil {
		return nil, nil, err
	}

	return s.GetTestCaseAttachment(ctx, projectID, caseID, attachmentID)
}

// DeleteTestResultAttachment removes a file from a result of an open run, on the same terms as from a case
func (s *Service) DeleteTestResultAttachment(ctx context.Context, projectID string, runID string, resultID string,
	attachmentID string, userID string, isAdmin bool,
) error {
	caseID, err := s.resultAttachmentCase(ctx, projectID, runID, resultID, attachmentID)
	if err != nil {
		return err
	}

	return s.DeleteTestCaseAttachment(ctx, projectID, caseID, attachmentID, userID, isAdmin)
}

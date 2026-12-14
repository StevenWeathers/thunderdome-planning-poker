package integration

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// UsedForProjectImport marks a connection as used to import a project's issues
const UsedForProjectImport = "project_import"

const (
	// a claim on an import lasts this long without a sign of life
	importLease = 3 * time.Minute
	// a scan reads pages for this long before it gives the worker back to others
	importSlice = 30 * time.Second
	// an import claimed this often without making progress is given up
	importMaxAttempts = 6
)

// ImportStore keeps imports and the issues read for them
type ImportStore interface {
	CreateImport(ctx context.Context, imp thunderdome.ProjectImport) (thunderdome.ProjectImport, error)
	// CreateStagedImport stores an import whose issues are read already, from a file, as ready to be looked at
	CreateStagedImport(ctx context.Context, imp thunderdome.ProjectImport, items []thunderdome.ImportItem, summary thunderdome.ImportSummary) (thunderdome.ProjectImport, error)
	GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error)
	CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error)
	ClaimImport(ctx context.Context, lease time.Duration) (thunderdome.ProjectImport, bool, error)
	AddScanned(ctx context.Context, importID string, items []thunderdome.ImportItem, cursor string) (int, error)
	ScannedForSummary(ctx context.Context, importID string) ([]thunderdome.ImportItem, error)
	FinishScan(ctx context.Context, importID string, summary thunderdome.ImportSummary) error
	ReleaseImport(ctx context.Context, importID string, wait time.Duration) error
	FailImport(ctx context.Context, importID string, reason string) error
	CancelImport(ctx context.Context, projectID string, importID string) error
	SaveImportMapping(ctx context.Context, projectID string, importID string, mapping thunderdome.ImportMapping) error
	StartImportRun(ctx context.Context, projectID string, importID string) error
	FinishImport(ctx context.Context, importID string) error
}

// ImportWriter makes work items of the issues an import has read
type ImportWriter interface {
	// WriteImportChunk writes some of the issues still to do and reports how many are left. It returns
	// thunderdome.ErrImportState when the import is no longer running.
	WriteImportChunk(ctx context.Context, imp thunderdome.ProjectImport, limit int) (int, error)
	// WriteImportSprintRecords records what was in the sprints that were made, once all the issues are written
	WriteImportSprintRecords(ctx context.Context, imp thunderdome.ProjectImport) error
	WriteImportLinks(ctx context.Context, imp thunderdome.ProjectImport) error
	// StartImportFiles reports whether there are files of the issues to copy, which the mapping asked for, and has the
	// import go on to copy them
	StartImportFiles(ctx context.Context, imp thunderdome.ProjectImport) (bool, error)
	NextImportFiles(ctx context.Context, imp thunderdome.ProjectImport, limit int) ([]thunderdome.ImportFiles, error)
	// AddImportedAttachment reports false for a file that was copied before
	AddImportedAttachment(ctx context.Context, imp thunderdome.ProjectImport, itemID string,
		source thunderdome.ImportAttachment, file thunderdome.ItemAttachmentFile, maxTotalBytes int64) (bool, error)
	FinishImportFiles(ctx context.Context, imp thunderdome.ProjectImport, sourceKey string, copied int, skipped int, failed int) error
	// GiveUpImportFiles counts the files not yet copied as failed and ends the copying
	GiveUpImportFiles(ctx context.Context, imp thunderdome.ProjectImport) error
	// AddImportedPicture keeps a picture a text shows, returning its ID in the project
	AddImportedPicture(ctx context.Context, imp thunderdome.ProjectImport, image thunderdome.ProjectImage) (string, error)
	// ReplaceImportedDescription and ReplaceImportedComment change a text an import wrote to show the pictures that were
	// copied, only while nobody has changed it, and report whether they did
	ReplaceImportedDescription(ctx context.Context, imp thunderdome.ProjectImport, itemID string, written string, replacement string) (bool, error)
	ReplaceImportedComment(ctx context.Context, imp thunderdome.ProjectImport, itemID string, commentID string, written string, replacement string) (bool, error)
}

// how many issues are written in one go
const importChunk = 50

// StartImportRun has an import whose issues are read and mapping is saved write its work items, after making the types,
// statuses and priorities the mapping asks for. Only those who administer the project's owner can ask for them.
func (s *Service) StartImportRun(ctx context.Context, projectID string, importID string, canCreate bool) error {
	imp, err := s.readyImport(ctx, projectID, importID)
	if err != nil {
		return err
	}
	if imp.Mapping == nil {
		return thunderdome.ErrImportState
	}
	if err := s.createRequested(ctx, projectID, imp, canCreate); err != nil {
		return err
	}

	if err := s.Imports.StartImportRun(ctx, projectID, importID); err != nil {
		return err
	}
	s.wake()

	return nil
}

// write makes work items of the issues an import has read, as long as the slice allows, and when there are no more
// joins them as they were joined. It needs no connection, as everything it writes is already here.
func (s *Service) write(ctx context.Context, imp thunderdome.ProjectImport) error {
	if imp.CopyingFiles {
		if imp.ConnectionID == "" {
			if err := s.Writer.GiveUpImportFiles(ctx, imp); err != nil {
				return s.filesRetry(ctx, imp, err)
			}

			return s.Imports.FinishImport(ctx, imp.ID)
		}

		return s.copyFiles(ctx, imp)
	}
	deadline := time.Now().Add(importSlice)

	for {
		remaining, err := s.Writer.WriteImportChunk(ctx, imp, importChunk)
		if errors.Is(err, thunderdome.ErrImportState) {
			return nil
		} else if err != nil {
			s.Logger.Ctx(ctx).Warn("project import write failed", zap.Error(err), zap.String("import_id", imp.ID))
			return s.Imports.ReleaseImport(ctx, imp.ID, min(retryBase<<min(imp.Attempts, 5), retryMax))
		}

		if remaining == 0 {
			if err := s.Writer.WriteImportSprintRecords(ctx, imp); err != nil {
				s.Logger.Ctx(ctx).Warn("project import sprints failed", zap.Error(err), zap.String("import_id", imp.ID))
				return s.Imports.ReleaseImport(ctx, imp.ID, min(retryBase<<min(imp.Attempts, 5), retryMax))
			}
			if err := s.Writer.WriteImportLinks(ctx, imp); err != nil {
				s.Logger.Ctx(ctx).Warn("project import links failed", zap.Error(err), zap.String("import_id", imp.ID))
				return s.Imports.ReleaseImport(ctx, imp.ID, min(retryBase<<min(imp.Attempts, 5), retryMax))
			}

			// the files go last, with the connection, whereas everything before needed nothing but what is here
			copying, err := s.Writer.StartImportFiles(ctx, imp)
			if err != nil {
				s.Logger.Ctx(ctx).Warn("project import files failed", zap.Error(err), zap.String("import_id", imp.ID))
				return s.Imports.ReleaseImport(ctx, imp.ID, min(retryBase<<min(imp.Attempts, 5), retryMax))
			}
			if copying {
				return s.Imports.ReleaseImport(ctx, imp.ID, 0)
			}

			return s.Imports.FinishImport(ctx, imp.ID)
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return s.Imports.ReleaseImport(ctx, imp.ID, 0)
		}
	}
}

// StartImport begins reading the issues of a project of another tool, to be imported into a project of Thunderdome.
// The actor must already be allowed to import into it. The issues are read with the actor's own connection.
func (s *Service) StartImport(ctx context.Context, actor Actor, projectID string, connectionID string, containerKey string,
) (thunderdome.ProjectImport, error) {
	var started thunderdome.ProjectImport
	if !validContainerKey(containerKey) {
		return started, thunderdome.ErrIssueSelectionInvalid
	}
	conn, _, err := s.usable(ctx, actor, connectionID)
	if err != nil {
		return started, err
	}
	if conn.Status == thunderdome.ConnectionStatusReconnect {
		return started, thunderdome.ErrConnectionReconnectRequired
	}
	client, err := s.openClient(ctx, conn)
	if err != nil {
		return started, err
	}
	if _, ok := client.(Exporter); !ok {
		return started, thunderdome.ErrConnectionUnsupported
	}
	if v, ok := client.(ContainerValidator); ok && !v.ValidContainerKey(containerKey) {
		return started, thunderdome.ErrIssueSelectionInvalid
	}

	started, err = s.Imports.CreateImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: actor.UserID, ConnectionID: conn.ID, Provider: conn.Provider,
		BaseURL: conn.BaseURL, ContainerKey: containerKey,
	})
	if err != nil {
		return started, err
	}
	s.wake()

	return started, nil
}

// CurrentImport returns the import the project is busy with, otherwise the latest that ended
func (s *Service) CurrentImport(ctx context.Context, projectID string) (thunderdome.ProjectImport, error) {
	return s.Imports.CurrentImport(ctx, projectID)
}

// GetImport returns an import of the project
func (s *Service) GetImport(ctx context.Context, projectID string, importID string) (thunderdome.ProjectImport, error) {
	return s.Imports.GetImport(ctx, projectID, importID)
}

// CancelImport ends an import that hasn't finished
func (s *Service) CancelImport(ctx context.Context, projectID string, importID string) error {
	return s.Imports.CancelImport(ctx, projectID, importID)
}

// RunNextImport does a while of the work of one import that has some, reporting whether there was one
func (s *Service) RunNextImport(ctx context.Context) (bool, error) {
	imp, ok, err := s.Imports.ClaimImport(ctx, importLease)
	if err != nil || !ok {
		return false, err
	}

	switch {
	// the work items are written by then, only their files are given up
	case imp.Attempts > importMaxAttempts && imp.State == thunderdome.ImportStateRunning && imp.CopyingFiles:
		err = s.Writer.GiveUpImportFiles(ctx, imp)
		if err == nil {
			err = s.Imports.FinishImport(ctx, imp.ID)
		}
	case imp.Attempts > importMaxAttempts:
		err = s.Imports.FailImport(ctx, imp.ID, thunderdome.ImportReasonFailed)
	case imp.State == thunderdome.ImportStateScanning:
		err = s.scan(ctx, imp)
	case imp.State == thunderdome.ImportStateRunning && s.Writer != nil:
		err = s.write(ctx, imp)
	default:
		err = s.Imports.FailImport(ctx, imp.ID, thunderdome.ImportReasonFailed)
	}

	return true, err
}

// scan reads pages of the project's issues, as long as the slice allows, then summarizes them or leaves the rest for
// the next claim. Reading a page again after a restart is harmless.
func (s *Service) scan(ctx context.Context, imp thunderdome.ProjectImport) error {
	actor, err := s.actor(ctx, imp.UserID)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(importSlice)
	cursor := imp.Cursor

	for {
		var page thunderdome.ImportPage
		_, err := useClient(ctx, s, actor, imp.ConnectionID, UsedForProjectImport, func(e Exporter) error {
			var err error
			page, err = e.Export(ctx, imp.ContainerKey, cursor)
			return err
		})
		if err != nil {
			return s.scanFailed(ctx, imp, err)
		}

		stored, err := s.Imports.AddScanned(ctx, imp.ID, page.Items, page.NextCursor)
		if errors.Is(err, thunderdome.ErrImportState) {
			return nil
		} else if err != nil {
			return err
		}
		cursor = page.NextCursor

		if cursor == "" || stored >= thunderdome.ImportMaxItems {
			items, err := s.Imports.ScannedForSummary(ctx, imp.ID)
			if err != nil {
				return err
			}

			return s.Imports.FinishScan(ctx, imp.ID, Summarize(items, cursor != ""))
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			return s.Imports.ReleaseImport(ctx, imp.ID, 0)
		}
	}
}

// scanFailed ends the import for a reason that won't pass, or tries again later for one that may
func (s *Service) scanFailed(ctx context.Context, imp thunderdome.ProjectImport, err error) error {
	reason := ""
	switch {
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized), errors.Is(err, thunderdome.ErrConnectionReconnectRequired):
		reason = thunderdome.ImportReasonUnauthorized
	case errors.Is(err, thunderdome.ErrConnectionSubscriptionNeeded):
		reason = thunderdome.ImportReasonSubscription
	case errors.Is(err, thunderdome.ErrConnectionNotFound), errors.Is(err, thunderdome.ErrConnectionUnsupported),
		errors.Is(err, thunderdome.ErrConnectionAddressNotAllowed), errors.Is(err, thunderdome.ErrIssueSelectionInvalid):
		reason = thunderdome.ImportReasonUnavailable
	}
	if reason != "" {
		return s.Imports.FailImport(ctx, imp.ID, reason)
	}

	// each failure waits longer than the one before
	s.Logger.Ctx(ctx).Warn("project import read failed", zap.Error(err), zap.String("import_id", imp.ID))
	wait := retryBase << min(imp.Attempts, 5)

	return s.Imports.ReleaseImport(ctx, imp.ID, min(wait, retryMax))
}

// StartFileImport stages the issues read from a file a person uploaded, ready for them to match to the project as those
// read from another tool are. The source says what the file is of: its provider, and where they are known its site and
// container. The actor must already be allowed to import into the project.
func (s *Service) StartFileImport(ctx context.Context, actor Actor, projectID string, source thunderdome.ProjectImport,
	items []thunderdome.ImportItem,
) (thunderdome.ProjectImport, error) {
	if len(items) == 0 {
		return thunderdome.ProjectImport{}, thunderdome.ErrImportFileEmpty
	}
	if len(items) > thunderdome.ImportMaxItems {
		return thunderdome.ProjectImport{}, thunderdome.ErrImportFileTooMany
	}

	return s.Imports.CreateStagedImport(ctx, thunderdome.ProjectImport{
		ProjectID: projectID, UserID: actor.UserID, Provider: source.Provider, BaseURL: source.BaseURL,
		ContainerKey: source.ContainerKey,
	}, items, Summarize(items, false))
}

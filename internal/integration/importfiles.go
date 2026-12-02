package integration

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// how many issues have their files copied before the import is looked at again, as the files of one are many and large
const importFilesChunk = 5

// copyFiles copies the files attached to the issues an import wrote, as long as the slice allows, with the importer's
// own connection. An issue's files are dealt with together and recorded as done only then, so that what a restart repeats
// adds nothing twice. A connection that no longer works ends the copying, and the files left are counted as failed,
// as the work items are written already.
func (s *Service) copyFiles(ctx context.Context, imp thunderdome.ProjectImport) error {
	actor, err := s.actor(ctx, imp.UserID)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(importSlice)

	for {
		tasks, err := s.Writer.NextImportFiles(ctx, imp, importFilesChunk)
		if err != nil {
			return s.filesRetry(ctx, imp, err)
		}
		if len(tasks) == 0 {
			return s.Imports.FinishImport(ctx, imp.ID)
		}

		for _, task := range tasks {
			copied, skipped, failed, err := s.copyIssueFiles(ctx, actor, imp, task)
			switch {
			case errors.Is(err, thunderdome.ErrImportState):
				return nil
			case isFatalForFiles(err):
				s.Logger.Ctx(ctx).Warn("project import files can't go on", zap.Error(err), zap.String("import_id", imp.ID))
				if err := s.Writer.GiveUpImportFiles(ctx, imp); err != nil {
					return s.filesRetry(ctx, imp, err)
				}

				return s.Imports.FinishImport(ctx, imp.ID)
			case err != nil:
				return s.filesRetry(ctx, imp, err)
			}
			if err := s.Writer.FinishImportFiles(ctx, imp, task.SourceKey, copied, skipped, failed); err != nil {
				return s.filesRetry(ctx, imp, err)
			}
		}

		if time.Now().After(deadline) || ctx.Err() != nil {
			return s.Imports.ReleaseImport(ctx, imp.ID, 0)
		}
	}
}

// isFatalForFiles says whether an error means the connection can't be used for the rest of the import
func isFatalForFiles(err error) bool {
	return errors.Is(err, thunderdome.ErrConnectionUnauthorized) ||
		errors.Is(err, thunderdome.ErrConnectionReconnectRequired) ||
		errors.Is(err, thunderdome.ErrConnectionSubscriptionNeeded) ||
		errors.Is(err, thunderdome.ErrConnectionNotFound) ||
		errors.Is(err, thunderdome.ErrConnectionUnsupported) ||
		errors.Is(err, thunderdome.ErrConnectionAddressNotAllowed)
}

// filesRetry tries again later, for longer after each failure
func (s *Service) filesRetry(ctx context.Context, imp thunderdome.ProjectImport, err error) error {
	s.Logger.Ctx(ctx).Warn("project import files failed", zap.Error(err), zap.String("import_id", imp.ID))

	return s.Imports.ReleaseImport(ctx, imp.ID, min(retryBase<<min(imp.Attempts, 5), retryMax))
}

// copyIssueFiles copies the files of one issue, counting those copied, those left out because they can't be attached
// here, and those that couldn't be had. It returns an error for what asking again may change or what ends the copying.
func (s *Service) copyIssueFiles(ctx context.Context, actor Actor, imp thunderdome.ProjectImport,
	task thunderdome.ImportFiles,
) (copied int, skipped int, failed int, err error) {
	_, err = useClient(ctx, s, actor, imp.ConnectionID, UsedForProjectImport, func(f Fetcher) error {
		for _, source := range task.Attachments {
			// what is known of the file says if it can be, before it is fetched
			if !thunderdome.ItemAttachmentNameAllowed(source.Name) || source.Size <= 0 || source.Size > s.AttachmentMaxBytes {
				skipped++
				continue
			}

			data, err := f.Fetch(ctx, source.URL, s.AttachmentMaxBytes)
			switch {
			case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
				return err
			case err != nil && f.IsTemporary(err):
				return err
			case errors.Is(err, thunderdome.ErrFetchTooLarge):
				skipped++
				continue
			case err != nil:
				failed++
				continue
			}

			// the bytes have to be what the name says, as for a file attached by hand
			file, err := thunderdome.NewItemAttachmentFile(source.Name, data, s.AttachmentMaxBytes)
			if err != nil {
				skipped++
				continue
			}
			added, err := s.Writer.AddImportedAttachment(ctx, imp, task.ItemID, source, file, s.ProjectAttachmentsMaxBytes)
			switch {
			case errors.Is(err, thunderdome.ErrAttachmentQuotaReached):
				skipped++
			case errors.Is(err, thunderdome.ErrItemNotFound), errors.Is(err, thunderdome.ErrItemArchived):
				// gone, or changed since, which leaves its files nowhere to go
				skipped++
			case err != nil:
				return err
			case added:
				copied++
			}
		}

		return nil
	})

	return copied, skipped, failed, err
}

package integration

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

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

		pictures, left, err := s.copyTextPictures(ctx, f, imp, task)
		if err != nil {
			return err
		}
		copied += pictures
		skipped += left

		return nil
	})

	return copied, skipped, failed, err
}

// copyTextPictures copies the pictures of the other tool that an issue's description and comments show, and has the
// texts show the copies. What can't be copied stays a link to the tool, as it was written. It returns how many were
// copied and how many stayed links.
func (s *Service) copyTextPictures(ctx context.Context, f Fetcher, imp thunderdome.ProjectImport,
	task thunderdome.ImportFiles,
) (copied int, left int, err error) {
	// a picture used twice is fetched once
	bound := map[string]string{}
	keep := func(ctx context.Context, _ string, image thunderdome.ProjectImage) (string, error) {
		id, err := s.Writer.AddImportedPicture(ctx, imp, image)
		if err != nil {
			return "", err
		}

		return "/api/projects/" + imp.ProjectID + "/images/" + id, nil
	}

	type text struct {
		pictures thunderdome.ImportPictures
		replace  func(replacement string) (bool, error)
	}
	var texts []text
	if task.Description.ImagesHTML != "" {
		texts = append(texts, text{task.Description, func(replacement string) (bool, error) {
			return s.Writer.ReplaceImportedDescription(ctx, imp, task.ItemID, task.Description.HTML, replacement)
		}})
	}
	for _, c := range task.Comments {
		texts = append(texts, text{c.ImportPictures, func(replacement string) (bool, error) {
			return s.Writer.ReplaceImportedComment(ctx, imp, task.ItemID, c.ID, c.HTML, replacement)
		}})
	}

	for _, t := range texts {
		body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
		nodes, err := html.ParseFragment(strings.NewReader(t.pictures.ImagesHTML), body)
		if err != nil {
			left++
			continue
		}
		for _, node := range nodes {
			body.AppendChild(node)
		}

		copier := imageCopy{service: s, fetcher: f, keep: keep, bound: bound}
		res, err := copier.run(ctx, body)
		if err != nil {
			return copied, left, err
		}
		if res != nil {
			// the work item is gone, which leaves nothing to show them
			return copied, left, nil
		}

		var rendered strings.Builder
		for node := body.FirstChild; node != nil; node = node.NextSibling {
			if err := html.Render(&rendered, node); err != nil {
				left += copier.copied + copier.left
				continue
			}
		}
		applied, err := t.replace(rendered.String())
		if err != nil {
			return copied, left, err
		}
		if !applied {
			// changed meanwhile, which is left as it is. What was copied for it is pruned when nothing shows it.
			left += copier.copied + copier.left
			continue
		}
		copied += copier.copied
		left += copier.left
	}

	return copied, left, nil
}

package workitem

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// wikiExportFile is a picture or file of the project's wiki
type wikiExportFile struct {
	id, wikiID, kind string
}

func listWikiExportFiles(ctx context.Context, tx *sql.Tx, projectID string) ([]wikiExportFile, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT f.id, f.wiki_id, f.kind FROM thunderdome.wiki_file f
		JOIN thunderdome.wiki w ON w.id = f.wiki_id
		WHERE w.project_id = $1 ORDER BY f.created_at, f.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list export wiki files error: %w", err)
	}
	defer rows.Close()

	files := make([]wikiExportFile, 0)
	for rows.Next() {
		var f wikiExportFile
		if err := rows.Scan(&f.id, &f.wikiID, &f.kind); err != nil {
			return nil, fmt.Errorf("scan export wiki file error: %w", err)
		}
		files = append(files, f)
	}

	return files, rows.Err()
}

// exportWikiFiles writes the wiki's pictures and files, counted in the manifest along with those of work items
func (s *Service) exportWikiFiles(ctx context.Context, out *exportWriter,
	manifest *thunderdome.ProjectExportManifest, files []wikiExportFile,
) error {
	pages := &wiki.Service{DB: s.DB, Logger: s.Logger, Storage: s.Storage}

	for _, file := range files {
		if file.kind == "image" {
			image, err := pages.GetImage(ctx, file.wikiID, file.id)
			if errors.Is(err, thunderdome.ErrImageNotFound) {
				manifest.Images.Missing = append(manifest.Images.Missing, file.id)
				continue
			}
			if err != nil {
				return err
			}
			if err := out.writeFile("wiki/files/"+file.id+imageExtension(image.ContentType), image.Data); err != nil {
				return err
			}
			manifest.Images.Exported++
			continue
		}

		attachment, data, err := pages.GetAttachment(ctx, file.wikiID, file.id)
		if errors.Is(err, thunderdome.ErrAttachmentNotFound) {
			manifest.Attachments.Missing = append(manifest.Attachments.Missing, file.id)
			continue
		}
		if err != nil {
			return err
		}
		if err := out.writeFile("wiki/attachments/"+file.id+"/"+exportFileName(attachment.Name), data); err != nil {
			return err
		}
		manifest.Attachments.Exported++
	}

	return nil
}

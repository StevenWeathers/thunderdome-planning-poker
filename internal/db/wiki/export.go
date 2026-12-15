package wiki

import (
	"context"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// ExportFiles says what the images and files of the wiki with these IDs are, leaving out any that are gone
func (s *Service) ExportFiles(ctx context.Context, wikiID string, ids []string) ([]*thunderdome.WikiExportFile, error) {
	files := make([]*thunderdome.WikiExportFile, 0)
	if len(ids) == 0 {
		return files, nil
	}

	rows, err := s.DB.QueryContext(ctx,
		`SELECT id, kind = 'image', COALESCE(name, ''), content_type, size FROM thunderdome.wiki_file
		WHERE wiki_id = $1 AND id::text = ANY($2::text[]) ORDER BY created_at, id`, wikiID, ids)
	if err != nil {
		return nil, fmt.Errorf("list wiki export files error: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		file := &thunderdome.WikiExportFile{}
		if err := rows.Scan(&file.ID, &file.Image, &file.Name, &file.ContentType, &file.Size); err != nil {
			return nil, fmt.Errorf("scan wiki export file error: %w", err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wiki export files error: %w", err)
	}

	return files, nil
}

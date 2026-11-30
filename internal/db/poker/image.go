package poker

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"

	"go.uber.org/zap"
)

// projectImagePath matches the address of a project image in rich text, capturing the image's ID
var projectImagePath = regexp.MustCompile(`/api/projects/[0-9a-fA-F-]{36}/images/` +
	`([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})`)

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// recordStoryImages is RecordStoryImages for a story already saved, where failing must not fail the save
func (d *Service) recordStoryImages(ctx context.Context, storyID string, texts ...string) {
	if err := RecordStoryImages(ctx, d.DB, storyID, texts...); err != nil {
		d.Logger.Ctx(ctx).Error("record story images error", zap.Error(err), zap.String("story_id", storyID))
	}
}

// RecordStoryImages notes which project images a story's text shows, replacing what was noted before, so that they
// are kept while it does
func RecordStoryImages(ctx context.Context, db execer, storyID string, texts ...string) error {
	ids := make([]string, 0)
	for _, text := range texts {
		for _, match := range projectImagePath.FindAllStringSubmatch(text, -1) {
			ids = append(ids, match[1])
		}
	}

	if _, err := db.ExecContext(ctx,
		`DELETE FROM thunderdome.poker_story_image WHERE story_id = $1`, storyID,
	); err != nil {
		return fmt.Errorf("clear story images error: %w", err)
	}
	if len(ids) == 0 {
		return nil
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO thunderdome.poker_story_image (story_id, image_id)
		SELECT $1, id FROM thunderdome.project_image WHERE id = ANY($2::text[]::uuid[])`,
		storyID, ids,
	); err != nil {
		return fmt.Errorf("record story images error: %w", err)
	}

	return nil
}

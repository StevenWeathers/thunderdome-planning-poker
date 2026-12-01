package poker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// the sizes of the poker_story columns
const (
	storyNameMax      = 256
	storyReferenceMax = 128
	storyTypeMax      = 64
)

// AddImportedStories adds a story for each issue the game doesn't have yet, recording where it came from. The stories
// must be of issues the server fetched itself, as later writes to the tool go to what is recorded here.
func (d *Service) AddImportedStories(ctx context.Context, pokerID string, userID string,
	stories []thunderdome.ImportedStory,
) error {
	tx, err := d.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin imported stories error: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// holds the order of the stories while they are placed
	var id string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM thunderdome.poker WHERE id = $1 FOR NO KEY UPDATE`, pokerID,
	).Scan(&id); err != nil {
		return fmt.Errorf("find game for imported stories error: %w", err)
	}

	for _, story := range stories {
		source := story.Source
		var present bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.external_link l
				JOIN thunderdome.poker_story ps ON ps.id = l.poker_story_id
				WHERE ps.poker_id = $1 AND l.provider = $2 AND l.base_url = $3 AND l.external_id = $4)`,
			pokerID, source.Provider, source.BaseURL, source.ExternalID,
		).Scan(&present); err != nil {
			return fmt.Errorf("find imported story error: %w", err)
		}
		if present {
			continue
		}

		priority := story.Priority
		if priority == 0 {
			priority = 99
		}
		description := d.HTMLSanitizerPolicy.Sanitize(story.Description)
		var storyID string
		if err := tx.QueryRowContext(ctx,
			`INSERT INTO thunderdome.poker_story (poker_id, name, type, reference_id, link, description,
				acceptance_criteria, priority, position)
			VALUES ($1, $2, $3, $4, $5, $6, '', $7, (
				COALESCE((SELECT MAX(position) FROM thunderdome.poker_story WHERE poker_id = $1), -1) + 1
			))
			RETURNING id`,
			pokerID, truncate(story.Name, storyNameMax), truncate(story.Type, storyTypeMax),
			truncate(source.ExternalKey, storyReferenceMax), source.URL, description, priority,
		).Scan(&storyID); err != nil {
			return fmt.Errorf("add imported story error: %w", err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO thunderdome.external_link
				(provider, base_url, container_key, external_id, external_key, url, origin, created_by, poker_story_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			source.Provider, source.BaseURL, source.ContainerKey, source.ExternalID, source.ExternalKey, source.URL,
			thunderdome.LinkOriginImported, userID, storyID,
		); err != nil {
			return fmt.Errorf("record imported story link error: %w", err)
		}
		if err := RecordStoryImages(ctx, tx, storyID, description); err != nil {
			return err
		}
		if story.Images != nil {
			payload, err := json.Marshal(thunderdome.StoryImagesPayload{
				PokerID: pokerID, Expected: description, HTML: story.Images.HTML,
			})
			if err != nil {
				return fmt.Errorf("marshal story images payload: %w", err)
			}
			// in the same transaction, so that a story and the copying of its images are one thing
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO thunderdome.integration_job (kind, poker_story_id, user_id, connection_id, payload, state)
				VALUES ($1, $2, $3, $4, $5, 'pending')`,
				thunderdome.JobKindStoryImages, storyID, story.Images.UserID, story.Images.ConnectionID, string(payload),
			); err != nil {
				return fmt.Errorf("queue story images error: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit imported stories error: %w", err)
	}

	return nil
}

// truncate cuts text to a number of characters, as the columns count them
func truncate(text string, max int) string {
	runes := []rune(text)
	if len(runes) <= max {
		return text
	}

	return string(runes[:max])
}

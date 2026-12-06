package storyboard

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// GetStoryboardJourney reads whether a storyboard shows its journey rows, and what is written in them
func (d *Service) GetStoryboardJourney(ctx context.Context, storyboardID string) (*thunderdome.StoryboardJourney, error) {
	j := thunderdome.NewStoryboardJourney()

	if err := d.DB.QueryRowContext(ctx,
		`SELECT journey_enabled FROM thunderdome.storyboard WHERE id = $1`, storyboardID,
	).Scan(&j.Enabled); err != nil {
		return nil, fmt.Errorf("get storyboard journey enabled error: %w", err)
	}

	rows, err := d.DB.QueryContext(ctx,
		`SELECT column_id, row_kind, text, COALESCE(emotion, 0), COALESCE(persona_id::text, '')
		FROM thunderdome.storyboard_journey_cell WHERE storyboard_id = $1
		ORDER BY column_id, row_kind`, storyboardID)
	if err != nil {
		return nil, fmt.Errorf("get storyboard journey cells error: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		c := &thunderdome.StoryboardJourneyCell{}
		if err := rows.Scan(&c.ColumnID, &c.Row, &c.Text, &c.Emotion, &c.PersonaID); err != nil {
			return nil, fmt.Errorf("get storyboard journey cells scan error: %w", err)
		}
		j.Cells = append(j.Cells, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get storyboard journey cells rows error: %w", err)
	}

	return j, nil
}

// SetStoryboardJourneyEnabled shows or hides the journey rows of a storyboard
func (d *Service) SetStoryboardJourneyEnabled(ctx context.Context, storyboardID string, enabled bool) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard SET journey_enabled = $2, updated_date = NOW() WHERE id = $1`,
		storyboardID, enabled,
	); err != nil {
		return fmt.Errorf("set storyboard journey enabled error: %w", err)
	}

	return nil
}

// SetStoryboardStoryTemplate makes new stories of a storyboard start from the "As a, I want, so that" template, or not
func (d *Service) SetStoryboardStoryTemplate(ctx context.Context, storyboardID string, enabled bool) error {
	if _, err := d.DB.ExecContext(ctx,
		`UPDATE thunderdome.storyboard SET story_template = $2, updated_date = NOW() WHERE id = $1`,
		storyboardID, enabled,
	); err != nil {
		return fmt.Errorf("set storyboard story template error: %w", err)
	}

	return nil
}

// ReviseStoryboardJourneyCell writes a journey cell of a column of the storyboard. A cell with no text, emotion
// or persona is removed.
func (d *Service) ReviseStoryboardJourneyCell(ctx context.Context, storyboardID string, cell thunderdome.StoryboardJourneyCell) error {
	cell.Text = strings.TrimSpace(cell.Text)
	if !thunderdome.IsStoryboardJourneyRow(cell.Row) || !isUUID(cell.ColumnID) ||
		utf8.RuneCountInString(cell.Text) > thunderdome.StoryboardJourneyTextMaxLength ||
		(cell.Emotion != 0 && (cell.Emotion < thunderdome.StoryboardJourneyEmotionMin ||
			cell.Emotion > thunderdome.StoryboardJourneyEmotionMax)) ||
		(cell.PersonaID != "" && !isUUID(cell.PersonaID)) {
		return thunderdome.ErrStoryboardJourneyCellInvalid
	}

	var onBoard bool
	if err := d.DB.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_column WHERE id = $1 AND storyboard_id = $2)`,
		cell.ColumnID, storyboardID,
	).Scan(&onBoard); err != nil {
		return fmt.Errorf("revise storyboard journey cell column error: %w", err)
	}
	if !onBoard {
		return thunderdome.ErrStoryboardJourneyCellInvalid
	}
	if cell.PersonaID != "" {
		if err := d.DB.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM thunderdome.storyboard_persona WHERE id = $1 AND storyboard_id = $2)`,
			cell.PersonaID, storyboardID,
		).Scan(&onBoard); err != nil {
			return fmt.Errorf("revise storyboard journey cell persona error: %w", err)
		}
		if !onBoard {
			return thunderdome.ErrStoryboardJourneyCellInvalid
		}
	}

	if cell.Text == "" && cell.Emotion == 0 && cell.PersonaID == "" {
		if _, err := d.DB.ExecContext(ctx,
			`DELETE FROM thunderdome.storyboard_journey_cell WHERE storyboard_id = $1 AND column_id = $2 AND row_kind = $3`,
			storyboardID, cell.ColumnID, cell.Row,
		); err != nil {
			return fmt.Errorf("delete storyboard journey cell error: %w", err)
		}

		return nil
	}

	if _, err := d.DB.ExecContext(ctx,
		`INSERT INTO thunderdome.storyboard_journey_cell (storyboard_id, column_id, row_kind, text, emotion, persona_id)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, '')::uuid)
		ON CONFLICT (column_id, row_kind) DO UPDATE
		SET text = EXCLUDED.text, emotion = EXCLUDED.emotion, persona_id = EXCLUDED.persona_id, updated_date = NOW()`,
		storyboardID, cell.ColumnID, cell.Row, cell.Text, cell.Emotion, cell.PersonaID,
	); err != nil {
		return fmt.Errorf("revise storyboard journey cell error: %w", err)
	}

	return nil
}

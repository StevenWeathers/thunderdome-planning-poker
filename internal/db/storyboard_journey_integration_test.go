package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardJourney checks the journey rows of a storyboard and the templates new ones start from.
func TestStoryboardJourney(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner := insertUser(t, d)

	newBoard := func(t *testing.T) (boardID string, columnID string, personaID string) {
		t.Helper()
		boardID = insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'journey') RETURNING id`, owner)
		goalID := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
			VALUES ($1, 'goal', 'a0') RETURNING id`, boardID)
		columnID = insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
			VALUES ($1, $2, 'column', 'a0') RETURNING id`, boardID, goalID)
		personaID = insert(`INSERT INTO thunderdome.storyboard_persona (storyboard_id, name, role, description)
			VALUES ($1, 'Pat', 'Buyer', '') RETURNING id`, boardID)

		return boardID, columnID, personaID
	}

	t.Run("a storyboard has its journey off and empty", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		j, err := svc.GetStoryboardJourney(ctx, boardID)

		require.NoError(t, err)
		assert.False(t, j.Enabled)
		assert.Empty(t, j.Cells)
		board, err := svc.GetStoryboardByID(boardID, "")
		require.NoError(t, err)
		assert.False(t, board.StoryTemplate)
		assert.False(t, board.Journey.Enabled)
	})

	t.Run("the journey and the story template are turned on and off", func(t *testing.T) {
		boardID, _, _ := newBoard(t)

		require.NoError(t, svc.SetStoryboardJourneyEnabled(ctx, boardID, true))
		require.NoError(t, svc.SetStoryboardStoryTemplate(ctx, boardID, true))
		board, err := svc.GetStoryboardByID(boardID, "")
		require.NoError(t, err)
		assert.True(t, board.Journey.Enabled)
		assert.True(t, board.StoryTemplate)

		require.NoError(t, svc.SetStoryboardJourneyEnabled(ctx, boardID, false))
		j, _ := svc.GetStoryboardJourney(ctx, boardID)
		assert.False(t, j.Enabled)
	})

	t.Run("a cell is written, changed and removed when emptied", func(t *testing.T) {
		boardID, columnID, personaID := newBoard(t)

		require.NoError(t, svc.ReviseStoryboardJourneyCell(ctx, boardID, thunderdome.StoryboardJourneyCell{
			ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowEmotion, Text: "  Frustrated  ", Emotion: 2, PersonaID: personaID,
		}))
		j, err := svc.GetStoryboardJourney(ctx, boardID)
		require.NoError(t, err)
		require.Len(t, j.Cells, 1)
		assert.Equal(t, "Frustrated", j.Cells[0].Text)
		assert.Equal(t, 2, j.Cells[0].Emotion)
		assert.Equal(t, personaID, j.Cells[0].PersonaID)

		require.NoError(t, svc.ReviseStoryboardJourneyCell(ctx, boardID, thunderdome.StoryboardJourneyCell{
			ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowEmotion, Text: "Happy", Emotion: 5,
		}))
		j, _ = svc.GetStoryboardJourney(ctx, boardID)
		require.Len(t, j.Cells, 1)
		assert.Equal(t, "Happy", j.Cells[0].Text)
		assert.Equal(t, 5, j.Cells[0].Emotion)
		assert.Empty(t, j.Cells[0].PersonaID)

		require.NoError(t, svc.ReviseStoryboardJourneyCell(ctx, boardID, thunderdome.StoryboardJourneyCell{
			ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowEmotion,
		}))
		j, _ = svc.GetStoryboardJourney(ctx, boardID)
		assert.Empty(t, j.Cells)
	})

	t.Run("a cell that isn't of the board or isn't valid is refused", func(t *testing.T) {
		boardID, columnID, _ := newBoard(t)
		otherBoard, otherColumn, otherPersona := newBoard(t)
		_ = otherBoard

		for name, cell := range map[string]thunderdome.StoryboardJourneyCell{
			"unknown row":         {ColumnID: columnID, Row: "mood", Text: "x"},
			"emotion too high":    {ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowEmotion, Emotion: 6},
			"text too long":       {ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowStep, Text: strings.Repeat("a", thunderdome.StoryboardJourneyTextMaxLength+1)},
			"column of an other":  {ColumnID: otherColumn, Row: thunderdome.StoryboardJourneyRowStep, Text: "x"},
			"persona of an other": {ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowStep, Text: "x", PersonaID: otherPersona},
			"not an id":           {ColumnID: "nope", Row: thunderdome.StoryboardJourneyRowStep, Text: "x"},
		} {
			assert.ErrorIs(t, svc.ReviseStoryboardJourneyCell(ctx, boardID, cell), thunderdome.ErrStoryboardJourneyCellInvalid, name)
		}
		j, _ := svc.GetStoryboardJourney(ctx, boardID)
		assert.Empty(t, j.Cells)
	})

	t.Run("deleting a column removes its cells", func(t *testing.T) {
		boardID, columnID, _ := newBoard(t)
		require.NoError(t, svc.ReviseStoryboardJourneyCell(ctx, boardID, thunderdome.StoryboardJourneyCell{
			ColumnID: columnID, Row: thunderdome.StoryboardJourneyRowActivity, Text: "x",
		}))

		_, err := d.DB.ExecContext(ctx, `DELETE FROM thunderdome.storyboard_column WHERE id = $1`, columnID)
		require.NoError(t, err)

		j, _ := svc.GetStoryboardJourney(ctx, boardID)
		assert.Empty(t, j.Cells)
	})

	t.Run("a board saved as a template starts new boards with its structure but not its stories", func(t *testing.T) {
		boardID, columnID, _ := newBoard(t)
		require.NoError(t, svc.SetStoryboardJourneyEnabled(ctx, boardID, true))
		_, err := svc.CreateStoryboardStory(boardID, insert(`SELECT goal_id::text FROM thunderdome.storyboard_column WHERE id = $1`, columnID), columnID, owner, nil, "")
		require.NoError(t, err)
		team := insert(`INSERT INTO thunderdome.team (name) VALUES ('templates') RETURNING id`)

		template := &thunderdome.StoryboardTemplate{Name: "Mine", CreatedBy: owner, TeamID: &team}
		require.NoError(t, svc.CreateStoryboardTemplateFromStoryboard(ctx, boardID, template))
		assert.False(t, template.IsPublic)
		require.Len(t, template.Data.Goals, 1)
		assert.Equal(t, "column", template.Data.Goals[0].Columns[0].Name)
		assert.True(t, template.Data.JourneyEnabled)

		fresh := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'fresh') RETURNING id`, owner)
		require.NoError(t, svc.ApplyStoryboardTemplate(ctx, fresh, team, template.ID, false, true))
		board, err := svc.GetStoryboardByID(fresh, "")
		require.NoError(t, err)
		require.Len(t, board.Goals, 1)
		require.Len(t, board.Goals[0].Columns, 1)
		assert.Equal(t, "column", board.Goals[0].Columns[0].Name)
		assert.Empty(t, board.Goals[0].Columns[0].Stories)
		require.Len(t, board.Personas, 1)
		assert.True(t, board.Journey.Enabled)
	})

	t.Run("the built in templates can be used by anyone", func(t *testing.T) {
		templates, err := svc.GetAvailableStoryboardTemplates(ctx, "", true)
		require.NoError(t, err)
		names := map[string]*thunderdome.StoryboardTemplate{}
		for _, tpl := range templates {
			names[tpl.Name] = tpl
		}
		require.Contains(t, names, "Story map")
		require.Contains(t, names, "User journey")
		require.Contains(t, names, "Impact map")
		assert.True(t, names["User journey"].Data.JourneyEnabled)

		fresh := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'journey template') RETURNING id`, owner)
		require.NoError(t, svc.ApplyStoryboardTemplate(ctx, fresh, "", names["User journey"].ID, true, true))
		board, err := svc.GetStoryboardByID(fresh, "")
		require.NoError(t, err)
		require.Len(t, board.Goals, 1)
		assert.Len(t, board.Goals[0].Columns, 5)
		assert.True(t, board.Journey.Enabled)
	})

	t.Run("team and organization templates need a subscription when subscriptions are on", func(t *testing.T) {
		org := insert(`INSERT INTO thunderdome.organization (name) VALUES ('tpl org') RETURNING id`)
		team := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('tpl team', $1) RETURNING id`, org)
		boardID, _, _ := newBoard(t)
		own := &thunderdome.StoryboardTemplate{Name: "Team's", CreatedBy: owner, TeamID: &team}
		require.NoError(t, svc.CreateStoryboardTemplateFromStoryboard(ctx, boardID, own))
		shared := &thunderdome.StoryboardTemplate{Name: "Org's", CreatedBy: owner, OrganizationID: &org}
		require.NoError(t, svc.CreateStoryboardTemplateFromStoryboard(ctx, boardID, shared))
		ids := func(subscriptions bool) []string {
			list, err := svc.GetAvailableStoryboardTemplates(ctx, team, subscriptions)
			require.NoError(t, err)
			out := make([]string, 0)
			for _, tpl := range list {
				out = append(out, tpl.ID)
			}

			return out
		}

		assert.Contains(t, ids(false), own.ID)
		assert.Contains(t, ids(false), shared.ID)
		assert.NotContains(t, ids(true), own.ID)
		assert.NotContains(t, ids(true), shared.ID)
		require.ErrorIs(t, svc.ApplyStoryboardTemplate(ctx, boardID, team, own.ID, true, true), thunderdome.ErrStoryboardTemplateNotFound)

		insert(`INSERT INTO thunderdome.subscription (user_id, organization_id, customer_id, subscription_id, expires, type)
			VALUES ($1, $2, 'c', 's', NOW() + INTERVAL '1 day', 'organization') RETURNING id`, owner, org)
		assert.Contains(t, ids(true), own.ID)
		assert.Contains(t, ids(true), shared.ID)
	})

	t.Run("a template is deleted from its own scope only", func(t *testing.T) {
		boardID, _, _ := newBoard(t)
		team := insert(`INSERT INTO thunderdome.team (name) VALUES ('del team') RETURNING id`)
		otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('other team') RETURNING id`)
		template := &thunderdome.StoryboardTemplate{Name: "Gone", CreatedBy: owner, TeamID: &team}
		require.NoError(t, svc.CreateStoryboardTemplateFromStoryboard(ctx, boardID, template))

		assert.ErrorIs(t, svc.DeleteStoryboardTemplate(ctx, "", otherTeam, template.ID), thunderdome.ErrStoryboardTemplateNotFound)
		assert.ErrorIs(t, svc.DeleteStoryboardTemplate(ctx, "", team, "nope"), thunderdome.ErrStoryboardTemplateNotFound)
		require.NoError(t, svc.DeleteStoryboardTemplate(ctx, "", team, template.ID))
		list, err := svc.GetStoryboardTemplates(ctx, "", team)
		require.NoError(t, err)
		assert.Empty(t, list)
	})
}

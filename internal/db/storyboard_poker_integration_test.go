package db_test

import (
	"context"
	"testing"

	"github.com/microcosm-cc/bluemonday"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/storyboard"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// TestStoryboardPoker checks stories are sent to a game, and that the points they are finalized with come back.
func TestStoryboardPoker(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	boards := &storyboard.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	games := &poker.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: bluemonday.UGCPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	owner := insertUser(t, d)

	boardID := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'poker') RETURNING id`, owner)
	goalOne := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'one', 'a0') RETURNING id`, boardID)
	goalTwo := insert(`INSERT INTO thunderdome.storyboard_goal (storyboard_id, name, display_order)
		VALUES ($1, 'two', 'a1') RETURNING id`, boardID)
	columnOne := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'c1', 'a0') RETURNING id`, boardID, goalOne)
	columnTwo := insert(`INSERT INTO thunderdome.storyboard_column (storyboard_id, goal_id, name, display_order)
		VALUES ($1, $2, 'c2', 'a0') RETURNING id`, boardID, goalTwo)
	story := func(goalID, columnID, name, order string, hidden bool) string {
		return insert(`INSERT INTO thunderdome.storyboard_story
			(storyboard_id, goal_id, column_id, name, content, display_order, hidden)
			VALUES ($1, $2, $3, $4, '<p>Details</p>', $5, $6) RETURNING id`,
			boardID, goalID, columnID, name, order, hidden)
	}
	// in the order of the board, not the order they were made in
	// a story that was just added has neither a name nor content
	blank := insert(`INSERT INTO thunderdome.storyboard_story (storyboard_id, goal_id, column_id, display_order)
		VALUES ($1, $2, $3, 'a9') RETURNING id`, boardID, goalTwo, columnTwo)
	later := story(goalTwo, columnTwo, "Later goal", "a0", false)
	second := story(goalOne, columnOne, "Second", "a1", false)
	first := story(goalOne, columnOne, "First", "a0", false)
	hidden := story(goalOne, columnOne, "Secret", "a2", true)
	insert(`INSERT INTO thunderdome.storyboard_story_criterion (storyboard_id, story_id, text)
		VALUES ($1, $2, 'It <works>') RETURNING id`, boardID, first)
	newGame := func() string { return insert(`INSERT INTO thunderdome.poker (name) VALUES ('Refine') RETURNING id`) }
	storyNames := func(gameID string) []string {
		names := make([]string, 0)
		for _, s := range games.GetStories(gameID, "") {
			names = append(names, s.Name)
		}

		return names
	}
	storyPoints := func(id string) string {
		var points string
		require.NoError(t, d.DB.QueryRow(`SELECT COALESCE(points, '') FROM thunderdome.storyboard_story WHERE id = $1`, id).Scan(&points))

		return points
	}

	t.Run("stories are added in the order of the board, with what they hold", func(t *testing.T) {
		gameID := newGame()

		added, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{later, second, first}, "https://td/storyboard/x")

		require.NoError(t, err)
		assert.Equal(t, 3, added)
		assert.Equal(t, []string{"First", "Second", "Later goal"}, storyNames(gameID))
		stories := games.GetStories(gameID, "")
		assert.Equal(t, "https://td/storyboard/x", stories[0].Link)
		assert.Contains(t, stories[0].Description, "Details")
		assert.Contains(t, stories[0].AcceptanceCriteria, "<li>It &lt;works&gt;</li>")
	})

	t.Run("a story without a name or content is added with a name of its own", func(t *testing.T) {
		gameID := newGame()

		added, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{blank}, "")

		require.NoError(t, err)
		assert.Equal(t, 1, added)
		assert.Equal(t, []string{"Untitled story"}, storyNames(gameID))
	})

	t.Run("a story the game already has isn't added again", func(t *testing.T) {
		gameID := newGame()
		_, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{first}, "")
		require.NoError(t, err)

		added, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{first, second}, "")

		require.NoError(t, err)
		assert.Equal(t, 1, added)
		assert.Equal(t, []string{"First", "Second"}, storyNames(gameID))
	})

	t.Run("a story hidden by a brainstorm, or of another storyboard, or none is refused and nothing is added", func(t *testing.T) {
		gameID := newGame()
		otherBoard := insert(`INSERT INTO thunderdome.storyboard (owner_id, name) VALUES ($1, 'other') RETURNING id`, owner)

		for name, ids := range map[string][]string{
			"hidden":  {first, hidden},
			"missing": {first, "00000000-0000-4000-8000-000000000000"},
			"none":    {},
		} {
			_, err := boards.AddStoriesToGame(ctx, boardID, gameID, ids, "")
			assert.ErrorIs(t, err, thunderdome.ErrStoryboardPokerStoriesInvalid, name)
		}
		_, err := boards.AddStoriesToGame(ctx, otherBoard, gameID, []string{first}, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardPokerStoriesInvalid)
		_, err = boards.AddStoriesToGame(ctx, boardID, "00000000-0000-4000-8000-000000000000", []string{first}, "")
		assert.ErrorIs(t, err, thunderdome.ErrStoryboardPokerGameInvalid)
		assert.Empty(t, storyNames(gameID))
	})

	t.Run("the points a story is finalized with are written back to the story it was sent from", func(t *testing.T) {
		gameID := newGame()
		_, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{first, second}, "")
		require.NoError(t, err)
		sent := games.GetStories(gameID, "")

		changed, err := boards.ApplyPokerEstimate(ctx, sent[0].ID, " 8 ")
		require.NoError(t, err)
		assert.Equal(t, boardID, changed)
		assert.Equal(t, "8", storyPoints(first))
		assert.Empty(t, storyPoints(second))

		// the same points again change nothing
		changed, err = boards.ApplyPokerEstimate(ctx, sent[0].ID, "8")
		require.NoError(t, err)
		assert.Empty(t, changed)

		// what says nothing about size, or doesn't fit, is not written
		for _, points := range []string{"", "?", "☕", "123456789"} {
			changed, err = boards.ApplyPokerEstimate(ctx, sent[0].ID, points)
			require.NoError(t, err)
			assert.Empty(t, changed, points)
		}
		assert.Equal(t, "8", storyPoints(first))

		// a story that wasn't sent from a storyboard
		plain, err := games.CreateStory(gameID, "Plain", "Story", "", "", "", "", 0)
		require.NoError(t, err)
		changed, err = boards.ApplyPokerEstimate(ctx, plain[len(plain)-1].ID, "5")
		require.NoError(t, err)
		assert.Empty(t, changed)
	})

	t.Run("the story knows the game it was last sent to, and falls back when that game is gone", func(t *testing.T) {
		gameID := newGame()
		_, err := boards.AddStoriesToGame(ctx, boardID, gameID, []string{later}, "")
		require.NoError(t, err)

		sentTo := func() *string { return storiesByID(boards.GetStoryboardGoals(boardID))[later].PokerGameID }
		require.NotNil(t, sentTo())
		assert.Equal(t, gameID, *sentTo())

		_, err = d.DB.Exec(`DELETE FROM thunderdome.poker WHERE id = $1`, gameID)
		require.NoError(t, err)
		// the game it was sent to before is the one it was last sent to now
		require.NotNil(t, sentTo())
		assert.NotEqual(t, gameID, *sentTo())
	})
}

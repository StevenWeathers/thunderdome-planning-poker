package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/poker"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestImportedPokerStories(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	games := &poker.Service{DB: d.DB, Logger: d.Logger, AESHashKey: "key", HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	userID := insertUser(t, d)
	gameID := insertID(t, d, `INSERT INTO thunderdome.poker (name) VALUES ('Refine') RETURNING id`)

	story := func(id, key string) thunderdome.ImportedStory {
		return thunderdome.ImportedStory{
			Name: strings.Repeat("é", 300), Type: "Bug", Priority: 2,
			Description: `<p onclick="x()">Do it<script>alert(1)</script></p>`,
			Source: thunderdome.ExternalRef{
				Provider: thunderdome.ProviderJiraCloud, BaseURL: "https://a.atlassian.net", ContainerKey: "ABC",
				ExternalID: id, ExternalKey: key, URL: "https://a.atlassian.net/browse/" + key,
			},
		}
	}

	require.NoError(t, games.AddImportedStories(ctx, gameID, userID, []thunderdome.ImportedStory{
		story("1", "ABC-1"), story("2", "ABC-2"),
	}))
	// again, with one more: the ones already there aren't added twice
	require.NoError(t, games.AddImportedStories(ctx, gameID, userID, []thunderdome.ImportedStory{
		story("1", "ABC-1"), story("3", "ABC-3"),
	}))

	stories := games.GetStories(gameID, userID)
	require.Len(t, stories, 3)
	assert.Equal(t, []string{"ABC-1", "ABC-2", "ABC-3"},
		[]string{stories[0].ReferenceID, stories[1].ReferenceID, stories[2].ReferenceID})
	assert.Equal(t, "https://a.atlassian.net/browse/ABC-1", stories[0].Link)
	assert.Equal(t, "<p>Do it</p>", stories[0].Description)
	assert.Len(t, []rune(stories[0].Name), 256)

	var provider, externalID, origin, createdBy string
	require.NoError(t, d.DB.QueryRow(`SELECT provider, external_id, origin, created_by FROM thunderdome.external_link
		WHERE poker_story_id = $1`, stories[0].ID).Scan(&provider, &externalID, &origin, &createdBy))
	assert.Equal(t, []string{thunderdome.ProviderJiraCloud, "1", "imported", userID},
		[]string{provider, externalID, origin, createdBy})

	// a link belongs to exactly one record
	_, err := d.DB.Exec(`INSERT INTO thunderdome.external_link (provider, base_url, external_id, external_key, url, origin)
		VALUES ('jira_cloud', 'x', '1', 'A-1', 'x', 'imported')`)
	assert.Error(t, err)

	// and goes with its story
	_, err = d.DB.Exec(`DELETE FROM thunderdome.poker_story WHERE id = $1`, stories[0].ID)
	require.NoError(t, err)
	var links int
	require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.external_link`).Scan(&links))
	assert.Equal(t, 2, links)
}

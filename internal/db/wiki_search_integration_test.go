package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiSearch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	author, outsider := insertUser(t, d), insertUser(t, d)

	orgID := insert(`INSERT INTO thunderdome.organization (name) VALUES ('Acme') RETURNING id`)
	teamID := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('Core', $1) RETURNING id`, orgID)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		teamID, author)
	require.NoError(t, err)
	projectID := insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
		VALUES ('SRCH', 'Search', $1) RETURNING id`, teamID)

	page := func(scope thunderdome.WikiScope, title string, body string) (string, string) {
		t.Helper()
		wikiID, err := svc.EnsureWiki(ctx, scope)
		require.NoError(t, err)
		pageID, err := svc.CreatePage(ctx, wikiID, author, nil,
			thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return wikiID, pageID
	}
	teamWiki, inTitle := page(thunderdome.WikiScope{TeamID: teamID}, "Zebra release", "<p>steps</p>")
	_, inBody := page(thunderdome.WikiScope{ProjectID: projectID}, "Notes",
		"<p>Before the <strong>zeb</strong>ra release, tag nothing.</p>")

	search := func(viewer string, words string) []*thunderdome.WikiSearchResult {
		t.Helper()
		found, count, err := svc.SearchPages(ctx, viewer, thunderdome.WikiSearchParams{Search: words, Limit: 10})
		require.NoError(t, err)
		assert.Len(t, found, count)
		return found
	}
	ids := func(found []*thunderdome.WikiSearchResult) []string {
		out := make([]string, 0, len(found))
		for _, result := range found {
			out = append(out, result.ID)
		}
		return out
	}

	// titles first, and formatting within a word doesn't hide it
	found := search(author, "zebra RELEASE")
	require.Equal(t, []string{inTitle, inBody}, ids(found))
	assert.Equal(t, thunderdome.WikiSearchResult{
		ID: inTitle, Title: "Zebra release", OwnerName: "Core", TeamID: teamID, OrganizationID: orgID,
		Verification: thunderdome.WikiVerificationUnverified,
	}, *found[0])
	assert.Equal(t, "Search", found[1].OwnerName)
	assert.Equal(t, projectID, found[1].ProjectID)
	assert.Equal(t, "Before the "+thunderdome.WikiSearchMarkStart+"zebra"+thunderdome.WikiSearchMarkEnd+" "+thunderdome.WikiSearchMarkStart+"release"+thunderdome.WikiSearchMarkEnd+", tag nothing", found[1].Snippet)

	// all the words, and not the markup
	assert.Empty(t, search(author, "zebra missing"))
	assert.Empty(t, search(author, "strong"))
	assert.Empty(t, search(outsider, "zebra"))
	assert.Subset(t, ids(search("", "zebra")), []string{inTitle, inBody})

	// a project with its wiki off, or archived, has none to find
	_, err = d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, 'wiki')`,
		projectID)
	require.NoError(t, err)
	assert.Equal(t, []string{inTitle}, ids(search(author, "zebra")))
	_, err = d.DB.Exec(`DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, projectID)
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.project SET archived_at = now() WHERE id = $1`, projectID)
	require.NoError(t, err)
	assert.Equal(t, []string{inTitle}, ids(search(author, "zebra")))

	require.NoError(t, svc.DeletePage(ctx, teamWiki, inTitle, author, true))
	assert.Empty(t, search(author, "zebra"), "a page in the trash isn't found")
}

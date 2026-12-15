package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiFullTextSearch(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	author := insertUser(t, d)
	other := insertID(t, d, `INSERT INTO thunderdome.users (name, type) VALUES ('owner', 'REGISTERED') RETURNING id`)
	orgID := insertID(t, d, `INSERT INTO thunderdome.organization (name) VALUES ('Acme') RETURNING id`)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{OrganizationID: orgID})
	require.NoError(t, err)
	otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{
		TeamID: insertID(t, d, `INSERT INTO thunderdome.team (name, organization_id) VALUES ('Core', $1) RETURNING id`, orgID),
	})
	require.NoError(t, err)

	page := func(wikiID, title, body string) string {
		t.Helper()
		id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}
	running := page(wikiID, "Weekly notes", "<p>The team was running the deploy checklist again.</p>")
	titled := page(wikiID, "Deploy checklist", "<p>Steps</p>")
	often := page(wikiID, "Ops", "<p>deploy deploy deploy deploy deploy checklist</p>")
	once := page(wikiID, "Misc", "<p>One deploy happened, and many other words follow to dilute it. "+
		strings.Repeat("filler ", 40)+"</p>")
	elsewhere := page(otherWiki, "Core deploy", "<p>checklist</p>")

	search := func(params thunderdome.WikiSearchParams) []*thunderdome.WikiSearchResult {
		t.Helper()
		params.Limit = 20
		found, count, err := svc.SearchPages(ctx, "", params)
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

	t.Run("a word is found by its stem, as written or by its start", func(t *testing.T) {
		assert.Contains(t, ids(search(thunderdome.WikiSearchParams{Search: "run"})), running, "run for running")
		assert.Contains(t, ids(search(thunderdome.WikiSearchParams{Search: "runs"})), running, "runs for running")
		assert.Contains(t, ids(search(thunderdome.WikiSearchParams{Search: "chec"})), running, "the start of a word")
		assert.Contains(t, ids(search(thunderdome.WikiSearchParams{Search: "CHECKLISTS deployed"})), running)
		assert.Empty(t, search(thunderdome.WikiSearchParams{Search: "checklist banana"}), "every word is needed")
		assert.Empty(t, search(thunderdome.WikiSearchParams{Search: "ecklist"}), "not the middle of a word")
	})

	t.Run("a word cannot change what the search means", func(t *testing.T) {
		for _, word := range []string{"deploy&!(", "'; DROP TABLE x; --", "a:*|b", "!", "() &"} {
			_, _, err := svc.SearchPages(ctx, "", thunderdome.WikiSearchParams{Search: word, Limit: 5})
			assert.NoError(t, err, word)
		}
		assert.Contains(t, ids(search(thunderdome.WikiSearchParams{Search: "deploy! (checklist)"})), titled)
	})

	t.Run("a title match comes first, then the page that has the words most", func(t *testing.T) {
		got := ids(search(thunderdome.WikiSearchParams{Search: "deploy checklist"}))
		require.Len(t, got, 4, "the pages with both words, of every wiki")
		assert.NotContains(t, got, once, "which lacks one")
		assert.Equal(t, titled, got[0], "both words in the title")
		assert.Equal(t, elsewhere, got[1], "one in the title comes before none")

		got = ids(search(thunderdome.WikiSearchParams{Search: "deploy", WikiID: wikiID}))
		assert.Less(t, indexOf(got, often), indexOf(got, once), "the word more often comes first")
	})

	t.Run("one wiki is searched on its own", func(t *testing.T) {
		assert.Equal(t, []string{elsewhere}, ids(search(thunderdome.WikiSearchParams{Search: "deploy", WikiID: otherWiki})))
		assert.NotContains(t, ids(search(thunderdome.WikiSearchParams{Search: "deploy", WikiID: wikiID})), elsewhere)
	})

	t.Run("pages are narrowed to their owner, and to the days they were saved", func(t *testing.T) {
		_, err := d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
			VALUES ($1, $2, 'MEMBER')`, orgID, other)
		require.NoError(t, err)
		require.NoError(t, svc.SetPageOwner(ctx, wikiID, titled, other))
		assert.Equal(t, []string{titled}, ids(search(thunderdome.WikiSearchParams{Search: "deploy", OwnerID: other})))
		assert.Equal(t, []string{titled}, ids(search(thunderdome.WikiSearchParams{OwnerID: other})), "no words needed")
		assert.NotContains(t, ids(search(thunderdome.WikiSearchParams{Search: "deploy", OwnerID: author})), titled)

		_, err = d.DB.Exec(`UPDATE thunderdome.wiki_page SET updated_at = '2026-06-10 12:00+00' WHERE id = $1`, once)
		require.NoError(t, err)
		_, err = d.DB.Exec(`UPDATE thunderdome.wiki_page SET updated_at = '2026-06-20 12:00+00' WHERE id = $1`, often)
		require.NoError(t, err)
		assert.Equal(t, []string{once}, ids(search(thunderdome.WikiSearchParams{
			Search: "deploy", ChangedFrom: "2026-06-01", ChangedTo: "2026-06-10"})), "the last day is included")
		assert.Equal(t, []string{often}, ids(search(thunderdome.WikiSearchParams{
			Search: "deploy", ChangedFrom: "2026-06-11", ChangedTo: "2026-06-30"})))
		assert.Empty(t, search(thunderdome.WikiSearchParams{ChangedTo: "2026-01-01"}))
	})

	t.Run("a snippet shows the words found as they are written, marked, and none for a title alone", func(t *testing.T) {
		snippets := map[string]string{}
		for _, result := range search(thunderdome.WikiSearchParams{Search: "running"}) {
			snippets[result.ID] = result.Snippet
		}
		assert.Equal(t, "The team was "+thunderdome.WikiSearchMarkStart+"running"+thunderdome.WikiSearchMarkEnd+
			" the deploy checklist again", snippets[running])

		for _, result := range search(thunderdome.WikiSearchParams{Search: "deploy checklist"}) {
			if result.ID == titled {
				assert.Empty(t, result.Snippet, "its words are in the title, and the text is only 'Steps'")
			}
		}
	})
}

func indexOf(ids []string, id string) int {
	for i, other := range ids {
		if other == id {
			return i
		}
	}
	return -1
}

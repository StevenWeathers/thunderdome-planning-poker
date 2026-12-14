package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiItemLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	author, reader, outsider := insertUser(t, d), insertUser(t, d), insertUser(t, d)

	orgID := insert(`INSERT INTO thunderdome.organization (name) VALUES ('o') RETURNING id`)
	teamID := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('t', $1) RETURNING id`, orgID)
	otherTeam := insert(`INSERT INTO thunderdome.team (name) VALUES ('other') RETURNING id`)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`,
		teamID, author)
	require.NoError(t, err)
	// someone who reads the organization's wiki without being able to open the team's project
	_, err = d.DB.Exec(`INSERT INTO thunderdome.organization_user (organization_id, user_id, role)
		VALUES ($1, $2, 'MEMBER')`, orgID, reader)
	require.NoError(t, err)

	newProject := func(key string, team string) (string, *thunderdome.Item) {
		t.Helper()
		projectID := insert(`INSERT INTO thunderdome.project (project_key, name, team_id)
			VALUES ($1, $1, $2) RETURNING id`, key, team)
		lookups, err := items.GetProjectItemLookups(ctx, projectID)
		require.NoError(t, err)
		item, err := items.CreateItem(ctx, projectID, author, thunderdome.ItemInput{
			Title: key + " work", TypeID: lookups.Types[0].ID, StatusID: lookups.Statuses[0].ID,
			PriorityID: lookups.Priorities[0].ID,
		})
		require.NoError(t, err)
		return projectID, item
	}
	projectID, item := newProject("LINK", teamID)
	_, elsewhere := newProject("AWAY", otherTeam)
	// two of the organization's projects share a key
	otherOrgTeam := insert(`INSERT INTO thunderdome.team (name, organization_id) VALUES ('u', $1) RETURNING id`, orgID)
	_, shared := newProject("SAME", teamID)
	newProject("SAME", otherOrgTeam)

	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{OrganizationID: orgID})
	require.NoError(t, err)
	body := "<p>" + item.ItemKey + " " + elsewhere.ItemKey + " " + shared.ItemKey + "</p>"
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plans", BodyHTML: body})
	require.NoError(t, err)

	linked := func(viewer string) []string {
		t.Helper()
		found, err := svc.LinkedItems(ctx, pageID, viewer)
		require.NoError(t, err)
		keys := make([]string, 0, len(found))
		for _, i := range found {
			keys = append(keys, i.Key)
		}
		return keys
	}
	pagesFor := func(viewer string) []*thunderdome.WikiItemPage {
		t.Helper()
		found, err := svc.ItemPages(ctx, projectID, item.ID, viewer)
		require.NoError(t, err)
		return found
	}

	// only the owner's projects, and no key two of them share
	assert.Equal(t, []string{item.ItemKey}, linked(""))
	assert.Equal(t, []string{item.ItemKey}, linked(author))
	assert.Empty(t, linked(reader), "only those who can open an item get a link to it")

	found := pagesFor(author)
	assert.Empty(t, found, "a team member outside the organization can't read its wiki")
	for _, viewer := range []string{"", reader} {
		found = pagesFor(viewer)
		require.Len(t, found, 1)
		assert.Equal(t, thunderdome.WikiItemPage{ID: pageID, Title: "Plans", OrganizationID: orgID}, *found[0])
	}
	assert.Empty(t, pagesFor(outsider))

	// the item of another project isn't reached through this one
	other, err := svc.ItemPages(ctx, projectID, elsewhere.ID, "")
	require.NoError(t, err)
	assert.Empty(t, other)

	require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 1,
		thunderdome.WikiPageInput{Title: "Plans", BodyHTML: "<p>nothing now</p>"}))
	assert.Empty(t, linked(""))
	require.NoError(t, svc.UpdatePage(ctx, wikiID, pageID, author, 2,
		thunderdome.WikiPageInput{Title: "Plans", BodyHTML: body}))
	require.NoError(t, svc.DeletePage(ctx, wikiID, pageID, author, true))
	assert.Empty(t, pagesFor(""), "a page in the trash names nothing")
}

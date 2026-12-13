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

func TestOwnerWikis(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, _ := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)

	scopes := []thunderdome.WikiScope{
		{OrganizationID: f.org}, {DepartmentID: f.dept}, {TeamID: f.team}, {ProjectID: f.teamProject},
		{TeamID: f.soloTeam},
	}
	wikis := make(map[string]thunderdome.WikiScope)
	for _, scope := range scopes {
		id, err := svc.WikiID(ctx, scope)
		require.NoError(t, err)
		assert.Empty(t, id, "nothing has been written yet")

		id, err = svc.EnsureWiki(ctx, scope)
		require.NoError(t, err)
		again, err := svc.EnsureWiki(ctx, scope)
		require.NoError(t, err)
		assert.Equal(t, id, again, "one wiki for each owner")
		found, err := svc.WikiID(ctx, scope)
		require.NoError(t, err)
		assert.Equal(t, id, found)
		wikis[id] = scope
	}
	assert.Len(t, wikis, len(scopes), "no owner shares another's")

	scope := thunderdome.WikiScope{TeamID: f.team}
	wikiID, err := svc.WikiID(ctx, scope)
	require.NoError(t, err)
	orgScope := thunderdome.WikiScope{OrganizationID: f.org}
	orgWiki, err := svc.WikiID(ctx, orgScope)
	require.NoError(t, err)

	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	size := int64(len(picture.Data))
	shown, err := svc.CreateImage(ctx, scope, wikiID, author, picture, 2*size)
	require.NoError(t, err)
	unused, err := svc.CreateImage(ctx, scope, wikiID, author, picture, 2*size)
	require.NoError(t, err)
	_, err = svc.CreateImage(ctx, scope, wikiID, author, picture, 2*size)
	assert.ErrorIs(t, err, thunderdome.ErrImageQuotaReached)
	_, err = svc.CreateImage(ctx, orgScope, orgWiki, author, picture, size)
	assert.NoError(t, err, "another owner has its own total")

	_, err = svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{
		Title: "Team page", BodyHTML: `<p><img src="/api/teams/` + f.team + `/wiki/files/` + shown + `" alt="shown"></p>`,
	})
	require.NoError(t, err)
	_, err = d.DB.Exec(`UPDATE thunderdome.wiki_file SET created_at = NOW() - INTERVAL '2 days'`)
	require.NoError(t, err)

	_, err = svc.CreateImage(ctx, scope, wikiID, author, picture, 2*size)
	require.NoError(t, err, "what no page shows makes room")
	_, err = svc.GetImage(ctx, wikiID, shown)
	assert.NoError(t, err)
	_, err = svc.GetImage(ctx, wikiID, unused)
	assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)

	// removing an owner removes its wiki
	_, err = d.DB.Exec(`DELETE FROM thunderdome.team WHERE id = $1`, f.soloTeam)
	require.NoError(t, err)
	gone, err := svc.WikiID(ctx, thunderdome.WikiScope{TeamID: f.soloTeam})
	require.NoError(t, err)
	assert.Empty(t, gone)
}

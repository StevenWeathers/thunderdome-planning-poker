package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/notification"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/wiki"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestWikiPages(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author, other := insertUser(t, d), insertUser(t, d)

	empty, err := svc.WikiID(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	assert.Empty(t, empty, "reading makes no wiki")
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	again, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	assert.Equal(t, wikiID, again)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.soloProject})
	require.NoError(t, err)

	create := func(wikiID string, userID string, parent *string, title string) string {
		id, err := svc.CreatePage(ctx, wikiID, userID, parent, thunderdome.WikiPageInput{Title: title})
		require.NoError(t, err)
		return id
	}
	// the pages as paths, read as a tree, as the list is only in order among siblings
	tree := func() []string {
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		paths := make([]string, 0, len(pages))
		var walk func(parent string, prefix string)
		walk = func(parent string, prefix string) {
			for _, page := range pages {
				under := ""
				if page.ParentID != nil {
					under = *page.ParentID
				}
				if under == parent {
					paths = append(paths, prefix+page.Title)
					walk(page.ID, prefix+page.Title+"/")
				}
			}
		}
		walk("", "")
		return paths
	}

	first := create(wikiID, author, nil, "First")
	second := create(wikiID, author, nil, "Second")
	child := create(wikiID, other, &first, "Child")

	t.Run("a save is sanitized, kept as a version and refused when the page changed", func(t *testing.T) {
		require.NoError(t, svc.UpdatePage(ctx, wikiID, first, author, 1, thunderdome.WikiPageInput{
			Title: "First", BodyHTML: `<p>one</p><script>alert(1)</script>`,
		}))
		page, err := svc.GetPage(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "<p>one</p>", page.BodyHTML)
		assert.Equal(t, 2, page.Version)
		assert.Equal(t, author, page.CreatedByID)
		assert.Equal(t, "integration", page.UpdatedByName)

		err = svc.UpdatePage(ctx, wikiID, first, other, 1, thunderdome.WikiPageInput{Title: "Mine"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageChanged)
		page, err = svc.GetPage(ctx, wikiID, first)
		require.NoError(t, err)
		assert.Equal(t, "First", page.Title)

		var versions int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page_version WHERE page_id = $1`, first).Scan(&versions))
		assert.Equal(t, 2, versions)
	})

	t.Run("a page is only reached through its own wiki", func(t *testing.T) {
		_, err := svc.GetPage(ctx, elsewhere, first)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		err = svc.UpdatePage(ctx, elsewhere, first, author, 2, thunderdome.WikiPageInput{Title: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.MovePage(ctx, elsewhere, first, "", nil, 0), thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.DeletePage(ctx, elsewhere, first, author, true), thunderdome.ErrWikiPageNotFound)
		_, err = svc.CreatePage(ctx, elsewhere, author, &first, thunderdome.WikiPageInput{Title: "x"})
		assert.ErrorIs(t, err, thunderdome.ErrWikiParentInvalid)
	})

	t.Run("pages move among and under each other, never under themselves", func(t *testing.T) {
		assert.Equal(t, []string{"First", "First/Child", "Second"}, tree())

		require.NoError(t, svc.MovePage(ctx, wikiID, second, "", nil, 0))
		assert.Equal(t, []string{"Second", "First", "First/Child"}, tree())

		require.NoError(t, svc.MovePage(ctx, wikiID, second, "", &first, 99))
		assert.Equal(t, []string{"First", "First/Child", "First/Second"}, tree())

		assert.ErrorIs(t, svc.MovePage(ctx, wikiID, first, "", &first, 0), thunderdome.ErrWikiParentInvalid)
		assert.ErrorIs(t, svc.MovePage(ctx, wikiID, first, "", &child, 0), thunderdome.ErrWikiParentInvalid)
	})

	t.Run("deleting takes the pages below, which only an admin may when others made them", func(t *testing.T) {
		assert.ErrorIs(t, svc.DeletePage(ctx, wikiID, first, author, false), thunderdome.ErrWikiPageForbidden)
		assert.Len(t, tree(), 3)
		require.NoError(t, svc.DeletePage(ctx, wikiID, second, author, false))
		require.NoError(t, svc.DeletePage(ctx, wikiID, first, author, true))
		assert.Empty(t, tree())
		_, err := svc.GetPage(ctx, wikiID, child)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	})

	t.Run("saves are listed newest first and read back", func(t *testing.T) {
		id := create(wikiID, author, nil, "Versions")
		require.NoError(t, svc.UpdatePage(ctx, wikiID, id, other, 1, thunderdome.WikiPageInput{
			Title: "Versions 2", BodyHTML: "<p>two</p>",
		}))

		versions, err := svc.ListVersions(ctx, wikiID, id, 10, 0)
		require.NoError(t, err)
		require.Len(t, versions, 2)
		assert.Equal(t, 2, versions[0].Version)
		assert.Equal(t, "Versions", versions[1].Title)
		assert.Equal(t, "integration", versions[1].CreatedByName)
		older, err := svc.ListVersions(ctx, wikiID, id, 10, 1)
		require.NoError(t, err)
		assert.Len(t, older, 1)

		version, err := svc.GetVersion(ctx, wikiID, id, 2)
		require.NoError(t, err)
		assert.Equal(t, "<p>two</p>", version.BodyHTML)
		_, err = svc.GetVersion(ctx, wikiID, id, 3)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		_, err = svc.GetVersion(ctx, elsewhere, id, 1)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		none, err := svc.ListVersions(ctx, elsewhere, id, 10, 0)
		require.NoError(t, err)
		assert.Empty(t, none)

		require.NoError(t, svc.DeletePage(ctx, wikiID, id, author, true))
		_, err = svc.GetVersion(ctx, wikiID, id, 1)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "a deleted page's history is closed")
		require.NoError(t, svc.PurgePage(ctx, wikiID, id))
	})

	t.Run("the trash restores what went together, and purges for good", func(t *testing.T) {
		// empties the trash the tests above filled
		trash := func() []*thunderdome.WikiTrashedPage {
			pages, err := svc.ListTrash(ctx, wikiID)
			require.NoError(t, err)
			return pages
		}
		for range 3 {
			for _, page := range trash() {
				require.NoError(t, svc.PurgePage(ctx, wikiID, page.ID))
			}
		}

		top := create(wikiID, author, nil, "Top")
		middle := create(wikiID, author, &top, "Middle")
		leaf := create(wikiID, author, &middle, "Leaf")
		early := create(wikiID, other, &top, "Early")
		require.NoError(t, svc.DeletePage(ctx, wikiID, early, other, false))
		require.NoError(t, svc.DeletePage(ctx, wikiID, top, author, false))

		listed := trash()
		require.Len(t, listed, 2)
		assert.Equal(t, "Top", listed[0].Title)
		assert.Equal(t, 3, listed[0].Pages)
		assert.Equal(t, author, listed[0].CreatedByID)
		assert.Equal(t, "integration", listed[0].DeletedByName)
		assert.Equal(t, "Early", listed[1].Title)

		assert.ErrorIs(t, svc.RestorePage(ctx, wikiID, top, other, false), thunderdome.ErrWikiPageForbidden)
		assert.ErrorIs(t, svc.RestorePage(ctx, elsewhere, top, author, true), thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.PurgePage(ctx, elsewhere, top), thunderdome.ErrWikiPageNotFound)

		// its parent is still deleted, so it comes back at the top
		require.NoError(t, svc.RestorePage(ctx, wikiID, early, other, false))
		assert.Contains(t, tree(), "Early")
		assert.ErrorIs(t, svc.RestorePage(ctx, wikiID, early, other, false), thunderdome.ErrWikiPageNotFound)
		assert.ErrorIs(t, svc.PurgePage(ctx, wikiID, early), thunderdome.ErrWikiPageNotFound,
			"only what is in the trash is purged")

		require.NoError(t, svc.RestorePage(ctx, wikiID, top, author, false))
		assert.Subset(t, tree(), []string{"Top", "Top/Middle", "Top/Middle/Leaf"})

		// a page deleted before the one above it stays in the trash when that is purged
		require.NoError(t, svc.DeletePage(ctx, wikiID, leaf, author, false))
		require.NoError(t, svc.DeletePage(ctx, wikiID, top, author, false))
		require.NoError(t, svc.PurgePage(ctx, wikiID, top))
		listed = trash()
		require.Len(t, listed, 1)
		assert.Equal(t, "Leaf", listed[0].Title)
		require.NoError(t, svc.RestorePage(ctx, wikiID, leaf, author, false))
		assert.Contains(t, tree(), "Leaf")
	})

	t.Run("the wiki goes with its project", func(t *testing.T) {
		_, err := d.DB.Exec(`DELETE FROM thunderdome.project WHERE id = $1`, f.teamProject)
		require.NoError(t, err)

		var pages int
		require.NoError(t, d.DB.QueryRow(
			`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID).Scan(&pages))
		assert.Zero(t, pages)
	})
}

func TestWikiPageLooks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan"})
	require.NoError(t, err)

	require.NoError(t, svc.SetPageLook(ctx, wikiID, id, thunderdome.WikiPageLook{Icon: "🚀", Cover: "color:blue"}))

	page, err := svc.GetPage(ctx, wikiID, id)
	require.NoError(t, err)
	assert.Equal(t, "🚀", page.Icon)
	assert.Equal(t, "color:blue", page.Cover)
	assert.Equal(t, 1, page.Version, "it isn't a save")
	pages, err := svc.ListPages(ctx, wikiID)
	require.NoError(t, err)
	assert.Equal(t, "🚀", pages[0].Icon)

	other, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.soloProject})
	require.NoError(t, err)
	assert.ErrorIs(t, svc.SetPageLook(ctx, other, id, thunderdome.WikiPageLook{}), thunderdome.ErrWikiPageNotFound)
}

func TestWikiPageFavorites(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, outsider := insertUser(t, d), insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	id, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan"})
	require.NoError(t, err)
	titles := func(userID string, viewerID string) []string {
		pages, err := svc.ListFavoritePages(ctx, userID, viewerID)
		require.NoError(t, err)
		found := make([]string, 0, len(pages))
		for _, page := range pages {
			found = append(found, page.Title)
		}
		return found
	}

	assert.ErrorIs(t, svc.SetPageFavorite(ctx, outsider, outsider, id, true), thunderdome.ErrWikiPageNotFound,
		"only of a page they can read")
	// a global admin, told by the empty viewer, can read every page
	require.NoError(t, svc.SetPageFavorite(ctx, author, "", id, true))
	require.NoError(t, svc.SetPageFavorite(ctx, author, "", id, true))
	assert.Equal(t, []string{"Plan"}, titles(author, ""))
	assert.Empty(t, titles(author, author), "not of one they can no longer read")
	assert.Empty(t, titles(outsider, ""), "they are each person's own")

	require.NoError(t, svc.SetPageFavorite(ctx, author, "", id, false))
	assert.Empty(t, titles(author, ""))
}

func TestWikiPageTemplates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	otherWiki, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil,
		thunderdome.WikiPageInput{Title: "Retro notes", BodyHTML: "<p>What went well</p>"})
	require.NoError(t, err)

	_, err = svc.CreateTemplate(ctx, otherWiki, pageID, "Notes")
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "only of the wiki's own pages")
	id, err := svc.CreateTemplate(ctx, wikiID, pageID, "Notes")
	require.NoError(t, err)
	_, err = svc.CreateTemplate(ctx, wikiID, pageID, "NOTES")
	assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNameTaken)

	templates, err := svc.ListTemplates(ctx, wikiID)
	require.NoError(t, err)
	assert.Equal(t, []*thunderdome.WikiTemplateSummary{{ID: id, Name: "Notes"}}, templates)
	template, err := svc.GetTemplate(ctx, wikiID, id)
	require.NoError(t, err)
	assert.Equal(t, "<p>What went well</p>", template.BodyHTML)
	assert.Equal(t, "rich", template.Format)
	_, err = svc.GetTemplate(ctx, otherWiki, id)
	assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNotFound)
	assert.ErrorIs(t, svc.DeleteTemplate(ctx, otherWiki, id), thunderdome.ErrWikiTemplateNotFound)

	for i := 1; i < thunderdome.WikiTemplatesMax; i++ {
		_, err = svc.CreateTemplate(ctx, wikiID, pageID, fmt.Sprintf("Notes %d", i))
		require.NoError(t, err)
	}
	_, err = svc.CreateTemplate(ctx, wikiID, pageID, "One more")
	assert.ErrorIs(t, err, thunderdome.ErrWikiTemplatesFull)

	require.NoError(t, svc.DeleteTemplate(ctx, wikiID, id))
	_, err = svc.GetTemplate(ctx, wikiID, id)
	assert.ErrorIs(t, err, thunderdome.ErrWikiTemplateNotFound)
}

func TestWikiPageComments(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, other := insertUser(t, d), insertUser(t, d)
	scope := thunderdome.WikiScope{ProjectID: f.teamProject}
	wikiID, err := svc.EnsureWiki(ctx, scope)
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	pageID, err := svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Plan"})
	require.NoError(t, err)

	assert.ErrorIs(t, svc.AddComment(ctx, elsewhere, pageID, author, "<p>Hi</p>", ""),
		thunderdome.ErrWikiPageNotFound, "only on the wiki's own pages")
	assert.ErrorIs(t, svc.AddComment(ctx, wikiID, pageID, author, "<p></p>", ""), thunderdome.ErrWikiCommentInvalid)
	require.NoError(t, svc.AddComment(ctx, wikiID, pageID, author, "<p>Ship it?</p><script>x</script>", ""))
	comments, err := svc.ListComments(ctx, wikiID, pageID)
	require.NoError(t, err)
	require.Len(t, comments, 1)
	first := comments[0]
	assert.Equal(t, "<p>Ship it?</p>", first.Comment)
	assert.Equal(t, author, first.UserID)
	assert.Nil(t, first.ParentID)

	// guests are told of nothing, and only those who can read the page of a reply
	_, err = d.DB.ExecContext(ctx, `UPDATE thunderdome.users SET type = 'ADMIN' WHERE id = $1`, author)
	require.NoError(t, err)
	require.NoError(t, svc.AddComment(ctx, wikiID, pageID, other, "<p>Yes</p>", first.ID))
	notices := &notification.Service{DB: d.DB, Logger: d.Logger}
	listed, err := notices.GetUserNotifications(ctx, author, false, true)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, thunderdome.NotificationTypeWikiCommentReply, listed[0].Type)
	assert.Equal(t, "Plan", listed[0].Data["name"])
	require.NoError(t, svc.AddCommentReaction(ctx, wikiID, other, first.ID, "+1"))
	comments, err = svc.ListComments(ctx, wikiID, pageID)
	require.NoError(t, err)
	require.Len(t, comments, 2)
	require.Len(t, comments[0].Reactions, 1)
	assert.ErrorIs(t, svc.AddComment(ctx, wikiID, pageID, author, "<p>No</p>", comments[1].ID),
		thunderdome.ErrWikiCommentParentInvalid, "replies don't nest")
	require.NoError(t, svc.DeleteCommentReaction(ctx, wikiID, other, comments[0].Reactions[0].ID))

	assert.ErrorIs(t, svc.EditComment(ctx, wikiID, other, first.ID, "<p>Mine now</p>", false),
		thunderdome.ErrWikiCommentForbidden)
	assert.ErrorIs(t, svc.DeleteComment(ctx, wikiID, other, first.ID, false), thunderdome.ErrWikiCommentForbidden)
	assert.ErrorIs(t, svc.DeleteComment(ctx, elsewhere, author, first.ID, true), thunderdome.ErrWikiCommentNotFound)
	require.NoError(t, svc.EditComment(ctx, wikiID, other, first.ID, "<p>Tidied</p>", true), "a moderator may")

	// deleting a comment takes its replies
	require.NoError(t, svc.DeleteComment(ctx, wikiID, author, first.ID, false))
	comments, err = svc.ListComments(ctx, wikiID, pageID)
	require.NoError(t, err)
	assert.Empty(t, comments)
}

func TestWikiPagePublicLinks(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.orgProject})
	require.NoError(t, err)
	id, err := svc.CreatePage(ctx, wikiID, author, nil,
		thunderdome.WikiPageInput{Title: "Plan", BodyHTML: "<p>Friday</p>"})
	require.NoError(t, err)

	_, err = svc.CreatePageShare(ctx, elsewhere, id, false)
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "only of the wiki's own pages")
	token, err := svc.CreatePageShare(ctx, wikiID, id, false)
	require.NoError(t, err)
	require.Len(t, token, thunderdome.WikiShareTokenLength)
	shared, err := svc.GetSharedPage(ctx, token, "")
	require.NoError(t, err)
	assert.Equal(t, "Plan", shared.Title)
	assert.Equal(t, f.teamProject, shared.ProjectID)
	page, err := svc.GetPage(ctx, wikiID, id)
	require.NoError(t, err)
	assert.True(t, page.Shared)

	replaced, err := svc.CreatePageShare(ctx, wikiID, id, false)
	require.NoError(t, err)
	_, err = svc.GetSharedPage(ctx, token, "")
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "a new link replaces the old")

	_, err = d.DB.ExecContext(ctx, `INSERT INTO thunderdome.project_disabled_feature (project_id, feature)
		VALUES ($1, 'wiki')`, f.teamProject)
	require.NoError(t, err)
	_, err = svc.GetSharedPage(ctx, replaced, "")
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "the project's wiki is off")
	_, err = d.DB.ExecContext(ctx, `DELETE FROM thunderdome.project_disabled_feature WHERE project_id = $1`, f.teamProject)
	require.NoError(t, err)

	require.NoError(t, svc.DeletePage(ctx, wikiID, id, author, true))
	_, err = svc.GetSharedPage(ctx, replaced, "")
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
	require.NoError(t, svc.RestorePage(ctx, wikiID, id, author, true))
	_, err = svc.GetSharedPage(ctx, replaced, "")
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound, "restoring a page doesn't share it again")
}

func TestWikiPageImport(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	wikiID, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.teamProject})
	require.NoError(t, err)
	_, err = svc.CreatePage(ctx, wikiID, author, nil, thunderdome.WikiPageInput{Title: "Here already"})
	require.NoError(t, err)

	home, child := uuid.NewString(), uuid.NewString()
	require.NoError(t, svc.ImportPages(ctx, wikiID, author, nil, []thunderdome.WikiImportPage{
		{ID: home, Title: "Home", BodyHTML: `<p>Hi<script>alert(1)</script></p>`},
		{ID: child, ParentID: home, Title: "Child"},
	}))

	pages, err := svc.ListPages(ctx, wikiID)
	require.NoError(t, err)
	require.Len(t, pages, 3)
	page, err := svc.GetPage(ctx, wikiID, home)
	require.NoError(t, err)
	assert.Equal(t, "<p>Hi</p>", page.BodyHTML)
	assert.Equal(t, 1, page.Position, "after the page already at the top")
	assert.Equal(t, 1, page.Version)
	under, err := svc.GetPage(ctx, wikiID, child)
	require.NoError(t, err)
	require.NotNil(t, under.ParentID)
	assert.Equal(t, home, *under.ParentID)

	// all or none: the second page's parent isn't there
	first := uuid.NewString()
	err = svc.ImportPages(ctx, wikiID, author, nil, []thunderdome.WikiImportPage{
		{ID: first, Title: "One"}, {ID: uuid.NewString(), ParentID: uuid.NewString(), Title: "Two"},
	})
	require.Error(t, err)
	_, err = svc.GetPage(ctx, wikiID, first)
	assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)

	// under a page chosen, after what is already there, and only one that is in the wiki
	landed := uuid.NewString()
	require.NoError(t, svc.ImportPages(ctx, wikiID, author, &home, []thunderdome.WikiImportPage{
		{ID: landed, Title: "Landed"},
	}))
	placed, err := svc.GetPage(ctx, wikiID, landed)
	require.NoError(t, err)
	require.NotNil(t, placed.ParentID)
	assert.Equal(t, home, *placed.ParentID)
	assert.Equal(t, 1, placed.Position, "after the child already there")
	missing := uuid.NewString()
	err = svc.ImportPages(ctx, wikiID, author, &missing, []thunderdome.WikiImportPage{{ID: uuid.NewString(), Title: "Lost"}})
	assert.ErrorIs(t, err, thunderdome.ErrWikiParentInvalid)
}

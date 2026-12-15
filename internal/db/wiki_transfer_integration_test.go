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

func TestWikiTransferTargets(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	// "kind:name" of each, which is how the targets are read
	named := func(scope thunderdome.WikiScope) []string {
		targets, err := svc.TransferTargets(ctx, scope)
		require.NoError(t, err)
		names := make([]string, len(targets))
		for i, target := range targets {
			names[i] = target.Kind + ":" + target.Name
		}
		return names
	}

	t.Run("a project is offered the owners above it, narrowest first", func(t *testing.T) {
		assert.Equal(t, []string{"team:integration", "department:integration", "organization:integration"},
			named(thunderdome.WikiScope{ProjectID: f.teamProject}))
		assert.Equal(t, []string{"department:integration", "organization:integration"},
			named(thunderdome.WikiScope{ProjectID: f.deptProject}))
		assert.Equal(t, []string{"organization:integration"}, named(thunderdome.WikiScope{ProjectID: f.orgProject}))
		assert.Equal(t, []string{"team:solo"}, named(thunderdome.WikiScope{ProjectID: f.soloProject}))
	})

	t.Run("an owner is offered those above and below it", func(t *testing.T) {
		assert.Equal(t, []string{"department:integration", "organization:integration", "project:team"},
			named(thunderdome.WikiScope{TeamID: f.team}))
		assert.Equal(t, []string{"organization:integration", "team:integration", "project:dept", "project:team"},
			named(thunderdome.WikiScope{DepartmentID: f.dept}))
		assert.Equal(t, []string{
			"department:integration", "team:integration", "project:dept", "project:org", "project:team",
		}, named(thunderdome.WikiScope{OrganizationID: f.org}))
		assert.Equal(t, []string{"project:solo"}, named(thunderdome.WikiScope{TeamID: f.soloTeam}))
	})

	t.Run("targets say where their owner is", func(t *testing.T) {
		targets, err := svc.TransferTargets(ctx, thunderdome.WikiScope{OrganizationID: f.org})
		require.NoError(t, err)
		for _, target := range targets {
			if target.Kind == thunderdome.WikiOwnerTeam {
				assert.Equal(t, f.team, target.ID)
				assert.Equal(t, f.dept, target.DepartmentID)
				assert.Equal(t, f.org, target.OrganizationID)
			}
		}
	})

	t.Run("archived projects and those without the wiki are left out", func(t *testing.T) {
		_, err := d.DB.Exec(`UPDATE thunderdome.project SET archived_at = NOW() WHERE id = $1`, f.deptProject)
		require.NoError(t, err)
		_, err = d.DB.Exec(`INSERT INTO thunderdome.project_disabled_feature (project_id, feature) VALUES ($1, $2)`,
			f.orgProject, thunderdome.ProjectFeatureWiki)
		require.NoError(t, err)

		assert.Equal(t, []string{"department:integration", "team:integration", "project:team"},
			named(thunderdome.WikiScope{OrganizationID: f.org}))
	})
}

func TestWikiPageTransfer(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author, other := insertUser(t, d), insertUser(t, d)

	from := thunderdome.WikiScope{ProjectID: f.teamProject}
	to := thunderdome.WikiScope{TeamID: f.team}
	fromWiki, err := svc.EnsureWiki(ctx, from)
	require.NoError(t, err)
	toWiki, err := svc.EnsureWiki(ctx, to)
	require.NoError(t, err)
	const (
		filesAddress = "/api/teams/team/wiki"
		pagesAddress = "/team/team/wiki"
	)

	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	attachment := thunderdome.ItemAttachmentFile{Name: "plan.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7")}
	image, err := svc.CreateImage(ctx, from, fromWiki, author, picture, 1000)
	require.NoError(t, err)
	file, err := svc.CreateAttachment(ctx, from, fromWiki, author, attachment, 1000)
	require.NoError(t, err)

	fromFiles := "/api/projects/" + f.teamProject + "/wiki"
	fromPages := "/projects/" + f.teamProject + "/wiki"
	create := func(wikiID string, userID string, parent *string, title string, body string) string {
		id, err := svc.CreatePage(ctx, wikiID, userID, parent, thunderdome.WikiPageInput{Title: title, BodyHTML: body})
		require.NoError(t, err)
		return id
	}
	neighbor := create(fromWiki, author, nil, "Neighbor", "<p>next door</p>")
	runbook := create(fromWiki, author, nil, "Runbook", "")
	child := create(fromWiki, author, &runbook, "Steps", "<p>steps</p>")
	body := `<p>See <a href="` + fromPages + `/` + child + `">the steps</a> and <a href="` + fromPages + `/` + neighbor +
		`">the neighbor</a>.</p><p><img src="` + fromFiles + `/files/` + image + `" alt="a picture"></p>` +
		`<p><a href="` + fromFiles + `/attachments/` + file + `">the plan</a></p>`
	require.NoError(t, svc.UpdatePage(ctx, fromWiki, runbook, author, 1, thunderdome.WikiPageInput{Title: "Runbook", BodyHTML: body}))
	require.NoError(t, svc.SetPageLook(ctx, fromWiki, runbook, thunderdome.WikiPageLook{Icon: "📘", Cover: "color:blue"}))
	require.NoError(t, svc.AddComment(ctx, fromWiki, runbook, author, "<p>hm</p>", ""))

	transfer := func(modify func(*thunderdome.WikiTransfer)) thunderdome.WikiTransfer {
		t := thunderdome.WikiTransfer{
			SourceWikiID: fromWiki, PageID: runbook, DestWikiID: toWiki, DestScope: to, UserID: other,
			IncludeChildren: true, FilesAddress: filesAddress, PagesAddress: pagesAddress,
			MaxImagesBytes: 1000, MaxAttachmentsBytes: 1000, AttachmentsAllowed: true,
		}
		if modify != nil {
			modify(&t)
		}
		return t
	}
	titles := func(wikiID string) []string {
		pages, err := svc.ListPages(ctx, wikiID)
		require.NoError(t, err)
		list := make([]string, len(pages))
		for i, page := range pages {
			list[i] = page.Title
		}
		return list
	}

	t.Run("a clone leaves the pages where they are and brings their images and files, with links to the copies", func(t *testing.T) {
		before := filesIn(t, dir)
		id, err := svc.TransferPage(ctx, transfer(nil))
		require.NoError(t, err)

		assert.ElementsMatch(t, []string{"Runbook", "Steps"}, titles(toWiki))
		assert.ElementsMatch(t, []string{"Neighbor", "Runbook", "Steps"}, titles(fromWiki), "the originals stay")
		assert.Equal(t, before+2, filesIn(t, dir), "the image and the file are kept again")

		copy, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		assert.Equal(t, "Runbook", copy.Title)
		assert.Equal(t, "📘", copy.Icon)
		assert.Equal(t, "color:blue", copy.Cover)
		assert.Equal(t, 1, copy.Version)
		assert.Equal(t, other, copy.CreatedByID)
		assert.Nil(t, copy.ParentID)
		comments, err := svc.ListComments(ctx, toWiki, id)
		require.NoError(t, err)
		assert.Empty(t, comments)

		// the images and files are the destination's own
		assert.NotContains(t, copy.BodyHTML, image)
		assert.NotContains(t, copy.BodyHTML, file)
		assert.NotContains(t, copy.BodyHTML, fromFiles)
		images := fileAddressIDs(copy.BodyHTML, filesAddress+"/files/")
		require.Len(t, images, 1)
		got, err := svc.GetImage(ctx, toWiki, images[0])
		require.NoError(t, err)
		assert.Equal(t, picture, *got)
		_, err = svc.GetImage(ctx, fromWiki, images[0])
		assert.ErrorIs(t, err, thunderdome.ErrImageNotFound)
		files := fileAddressIDs(copy.BodyHTML, filesAddress+"/attachments/")
		require.Len(t, files, 1)
		found, data, err := svc.GetAttachment(ctx, toWiki, files[0])
		require.NoError(t, err)
		assert.Equal(t, "plan.pdf", found.Name)
		assert.Equal(t, attachment.Data, data)

		// a link to a page that came along leads to its copy, and one to a page that didn't is only text
		pages, err := svc.ListPages(ctx, toWiki)
		require.NoError(t, err)
		var steps string
		for _, page := range pages {
			if page.Title == "Steps" {
				steps = page.ID
				require.NotNil(t, page.ParentID)
				assert.Equal(t, id, *page.ParentID)
			}
		}
		assert.Contains(t, copy.BodyHTML, `href="`+pagesAddress+`/`+steps+`"`)
		assert.NotContains(t, copy.BodyHTML, neighbor)
		assert.Contains(t, copy.BodyHTML, "the neighbor")
		assert.NotContains(t, copy.BodyHTML, "<a href=\""+fromPages)
		for _, page := range pages {
			// those below go with it
			if page.ParentID == nil {
				require.NoError(t, svc.DeletePage(ctx, toWiki, page.ID, other, true))
			}
		}
	})

	t.Run("pages can be sent without those below them, under a page, with a title of their own", func(t *testing.T) {
		parent := create(toWiki, other, nil, "Home", "")
		id, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.IncludeChildren = false
			t.ParentID = &parent
			t.Title = "  Moved runbook "
		}))
		require.NoError(t, err)

		page, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		assert.Equal(t, "Moved runbook", page.Title)
		require.NotNil(t, page.ParentID)
		assert.Equal(t, parent, *page.ParentID)
		assert.ElementsMatch(t, []string{"Home", "Moved runbook"}, titles(toWiki))
		// the link to the page left behind is text now
		assert.NotContains(t, page.BodyHTML, child)
		require.NoError(t, svc.DeletePage(ctx, toWiki, parent, other, true))
	})

	t.Run("a Markdown page keeps its source, with the new addresses", func(t *testing.T) {
		source := "# Guide\n\n[steps](" + fromPages + "/" + child + ")\n\n![a](" + fromFiles + "/files/" + image + ")\n"
		input := thunderdome.WikiPageInput{Title: "Guide", Format: thunderdome.WikiFormatMarkdown, Markdown: source}
		require.NoError(t, input.Normalize())
		guide, err := svc.CreatePage(ctx, fromWiki, author, nil, input)
		require.NoError(t, err)

		id, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.PageID, t.IncludeChildren = guide, false
		}))
		require.NoError(t, err)

		page, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		assert.Equal(t, "markdown", page.Format)
		assert.NotContains(t, page.Markdown, image)
		assert.Contains(t, page.Markdown, "![a]("+filesAddress+"/files/")
		assert.Contains(t, page.Markdown, "\nsteps\n", "the link is text, as the page it led to stayed")
		assert.Contains(t, page.BodyHTML, filesAddress+"/files/")
		require.NoError(t, svc.DeletePage(ctx, toWiki, id, other, true))
		require.NoError(t, svc.DeletePage(ctx, fromWiki, guide, author, true))
	})

	t.Run("a move trashes the pages it took, with their public links", func(t *testing.T) {
		_, err := svc.CreatePageShare(ctx, fromWiki, runbook, false)
		require.NoError(t, err)

		id, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.Move, t.UserID, t.Admin = true, author, true
		}))
		require.NoError(t, err)

		assert.ElementsMatch(t, []string{"Runbook", "Steps"}, titles(toWiki))
		assert.Equal(t, []string{"Neighbor"}, titles(fromWiki))
		_, err = svc.GetPage(ctx, fromWiki, runbook)
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageNotFound)
		trash, err := svc.ListTrash(ctx, fromWiki)
		require.NoError(t, err)
		var together int
		for _, trashed := range trash {
			if trashed.Title == "Runbook" {
				together = trashed.Pages
			}
		}
		assert.Equal(t, 2, together, "the pages that went together can come back together")
		var shared bool
		require.NoError(t, d.DB.QueryRow(
			`SELECT share_token IS NOT NULL FROM thunderdome.wiki_page WHERE id = $1`, runbook).Scan(&shared))
		assert.False(t, shared)
		moved, err := svc.GetPage(ctx, toWiki, id)
		require.NoError(t, err)
		assert.False(t, moved.Shared)

		// what the trash empties doesn't take the moved pages' images and files
		require.NoError(t, svc.PurgePage(ctx, fromWiki, runbook))
		_, err = d.DB.Exec(`UPDATE thunderdome.wiki_file SET created_at = NOW() - INTERVAL '2 days'`)
		require.NoError(t, err)
		_, err = svc.CreateImage(ctx, to, toWiki, author, picture, 1000)
		require.NoError(t, err)
		images := fileAddressIDs(moved.BodyHTML, filesAddress+"/files/")
		require.Len(t, images, 1)
		_, err = svc.GetImage(ctx, toWiki, images[0])
		assert.NoError(t, err)
		for _, page := range []string{id} {
			require.NoError(t, svc.DeletePage(ctx, toWiki, page, author, true))
		}
	})

	t.Run("a move takes the pages below too, whatever is asked, as they would be left under the trash", func(t *testing.T) {
		top := create(fromWiki, author, nil, "Top", "<p>x</p>")
		create(fromWiki, author, &top, "Below", "<p>y</p>")

		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.PageID, t.Move, t.IncludeChildren, t.UserID, t.Admin = top, true, false, author, true
		}))
		require.NoError(t, err)

		assert.Contains(t, titles(toWiki), "Below")
		assert.NotContains(t, titles(fromWiki), "Below")
		assert.NotContains(t, titles(fromWiki), "Top")
		for _, page := range []string{"Top", "Below"} {
			pages, err := svc.ListPages(ctx, toWiki)
			require.NoError(t, err)
			for _, found := range pages {
				if found.Title == page {
					require.NoError(t, svc.DeletePage(ctx, toWiki, found.ID, author, true))
				}
			}
		}
	})

	t.Run("only an admin moves pages that others made", func(t *testing.T) {
		made := create(fromWiki, author, nil, "Theirs", "<p>x</p>")
		before, after := titles(toWiki), filesIn(t, dir)

		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.PageID, t.Move = made, true
		}))
		assert.ErrorIs(t, err, thunderdome.ErrWikiPageForbidden)
		assert.Equal(t, before, titles(toWiki))
		assert.Equal(t, after, filesIn(t, dir))
		_, err = svc.GetPage(ctx, fromWiki, made)
		assert.NoError(t, err)

		_, err = svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) {
			t.PageID = made
		}))
		assert.NoError(t, err, "anyone who can write the destination may clone")
	})
}

func TestWikiPageTransferFailsWhole(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	store, dir := newFileStore(t)
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), Storage: store}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	from, to := thunderdome.WikiScope{ProjectID: f.teamProject}, thunderdome.WikiScope{TeamID: f.team}
	fromWiki, err := svc.EnsureWiki(ctx, from)
	require.NoError(t, err)
	toWiki, err := svc.EnsureWiki(ctx, to)
	require.NoError(t, err)
	elsewhere, err := svc.EnsureWiki(ctx, thunderdome.WikiScope{ProjectID: f.soloProject})
	require.NoError(t, err)

	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	attachment := thunderdome.ItemAttachmentFile{Name: "plan.pdf", ContentType: "application/pdf", Data: []byte("%PDF-1.7")}
	image, err := svc.CreateImage(ctx, from, fromWiki, author, picture, 1000)
	require.NoError(t, err)
	file, err := svc.CreateAttachment(ctx, from, fromWiki, author, attachment, 1000)
	require.NoError(t, err)
	body := `<p><img src="/api/projects/` + f.teamProject + `/wiki/files/` + image + `" alt="a"></p>` +
		`<p><a href="/api/projects/` + f.teamProject + `/wiki/attachments/` + file + `">plan</a></p>`
	page, err := svc.CreatePage(ctx, fromWiki, author, nil, thunderdome.WikiPageInput{Title: "Runbook", BodyHTML: body})
	require.NoError(t, err)

	transfer := func(modify func(*thunderdome.WikiTransfer)) thunderdome.WikiTransfer {
		t := thunderdome.WikiTransfer{
			SourceWikiID: fromWiki, PageID: page, DestWikiID: toWiki, DestScope: to, UserID: author,
			FilesAddress: "/api/teams/x/wiki", PagesAddress: "/team/x/wiki",
			MaxImagesBytes: 1000, MaxAttachmentsBytes: 1000, AttachmentsAllowed: true,
		}
		if modify != nil {
			modify(&t)
		}
		return t
	}
	pagesIn := func(wikiID string) (count int) {
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.wiki_page WHERE wiki_id = $1`, wikiID).Scan(&count))
		return count
	}
	filesOf := func(wikiID string) (count int) {
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.wiki_file WHERE wiki_id = $1`, wikiID).Scan(&count))
		return count
	}
	// nothing is left of a failed transfer: no page, no file row and no bytes kept
	untouched := func(t *testing.T, err error, want error) {
		t.Helper()
		assert.ErrorIs(t, err, want)
		assert.Zero(t, pagesIn(toWiki))
		assert.Zero(t, filesOf(toWiki))
		assert.Equal(t, 2, filesIn(t, dir))
		assert.Equal(t, 1, pagesIn(fromWiki))
	}

	t.Run("there is no room for the images", func(t *testing.T) {
		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.MaxImagesBytes = 5 }))
		untouched(t, err, thunderdome.ErrImageQuotaReached)
	})

	t.Run("there is no room for the files", func(t *testing.T) {
		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.MaxAttachmentsBytes = 5 }))
		untouched(t, err, thunderdome.ErrAttachmentQuotaReached)
	})

	t.Run("the destination takes no files", func(t *testing.T) {
		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.AttachmentsAllowed = false }))
		untouched(t, err, thunderdome.ErrAttachmentsUnavailable)
	})

	t.Run("the parent isn't a page of the destination", func(t *testing.T) {
		stranger, err := svc.CreatePage(ctx, elsewhere, author, nil, thunderdome.WikiPageInput{Title: "Stranger"})
		require.NoError(t, err)
		_, err = svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.ParentID = &stranger }))
		untouched(t, err, thunderdome.ErrWikiParentInvalid)
	})

	t.Run("the page isn't one of the source wiki's", func(t *testing.T) {
		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.SourceWikiID = elsewhere }))
		untouched(t, err, thunderdome.ErrWikiPageNotFound)
	})

	t.Run("a page is not sent to the wiki it is in", func(t *testing.T) {
		_, err := svc.TransferPage(ctx, transfer(func(t *thunderdome.WikiTransfer) { t.DestWikiID = fromWiki }))
		assert.ErrorIs(t, err, thunderdome.ErrWikiTransferInvalid)
		assert.Equal(t, 1, pagesIn(fromWiki))
	})

	t.Run("the destination is full", func(t *testing.T) {
		_, err := d.DB.Exec(
			`INSERT INTO thunderdome.wiki_page (wiki_id, title) SELECT $1, 'filler' FROM generate_series(1, $2::int)`,
			toWiki, thunderdome.WikiPagesMax)
		require.NoError(t, err)
		_, err = svc.TransferPage(ctx, transfer(nil))
		assert.ErrorIs(t, err, thunderdome.ErrWikiFull)
		assert.Equal(t, thunderdome.WikiPagesMax, pagesIn(toWiki))
		assert.Zero(t, filesOf(toWiki))
		assert.Equal(t, 2, filesIn(t, dir))
	})
}

func TestWikiPageTransferWithoutFileStorage(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	svc := &wiki.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	author := insertUser(t, d)
	from, to := thunderdome.WikiScope{ProjectID: f.teamProject}, thunderdome.WikiScope{DepartmentID: f.dept}
	fromWiki, err := svc.EnsureWiki(ctx, from)
	require.NoError(t, err)
	toWiki, err := svc.EnsureWiki(ctx, to)
	require.NoError(t, err)
	picture := thunderdome.ProjectImage{ContentType: "image/png", Data: []byte("pixels")}
	image, err := svc.CreateImage(ctx, from, fromWiki, author, picture, 1000)
	require.NoError(t, err)
	page, err := svc.CreatePage(ctx, fromWiki, author, nil, thunderdome.WikiPageInput{Title: "Picture",
		BodyHTML: `<p><img src="/api/projects/` + f.teamProject + `/wiki/files/` + image + `" alt="a"></p>`})
	require.NoError(t, err)

	id, err := svc.TransferPage(ctx, thunderdome.WikiTransfer{
		SourceWikiID: fromWiki, PageID: page, DestWikiID: toWiki, DestScope: to, UserID: author,
		FilesAddress: "/api/organizations/o/departments/d/wiki", PagesAddress: "/d/wiki", MaxImagesBytes: 1000,
	})
	require.NoError(t, err)

	copy, err := svc.GetPage(ctx, toWiki, id)
	require.NoError(t, err)
	images := fileAddressIDs(copy.BodyHTML, "/api/organizations/o/departments/d/wiki/files/")
	require.Len(t, images, 1)
	got, err := svc.GetImage(ctx, toWiki, images[0])
	require.NoError(t, err)
	assert.Equal(t, picture, *got, "kept in the database, as the site keeps them")
}

// fileAddressIDs gets the IDs that follow a prefix in the HTML
func fileAddressIDs(html string, prefix string) []string {
	var ids []string
	for rest := html; ; {
		at := strings.Index(rest, prefix)
		if at < 0 {
			return ids
		}
		rest = rest[at+len(prefix):]
		ids = append(ids, rest[:36])
	}
}

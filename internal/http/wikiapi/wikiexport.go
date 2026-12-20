package wikiapi

import (
	"archive/zip"
	"context"
	"fmt"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiexport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// exportTimeout is how long a wiki export may take to be written
const exportTimeout = 30 * time.Minute

// wikiExportMarkdown gets a page's Markdown, which a rich text page is converted to as its download is
func (s *Service) wikiExportMarkdown(ctx context.Context, wikiID string, pageID string) (*thunderdome.WikiPage, string, []string, error) {
	page, err := s.WikiDataSvc.GetPage(ctx, wikiID, pageID)
	if err != nil {
		return nil, "", nil, err
	}
	// a frame isn't read in a file, so the link of an embed stands in its place
	if page.Format == thunderdome.WikiFormatMarkdown {
		return page, embed.LinksInMarkdown(page.Markdown), nil, nil
	}
	source, lost, err := s.WikiDataSvc.ToMarkdown(page.BodyHTML)

	return page, embed.LinksInMarkdown(source), lost, err
}

// wikiExportSource gets what a page is written from for the target, with its properties and what the target can't
// hold of it
func (s *Service) wikiExportSource(ctx context.Context, wikiID string, pageID string, target string,
) (*thunderdome.WikiPage, string, []string, error) {
	if target != wikiexport.TargetConfluence {
		return s.wikiExportMarkdown(ctx, wikiID, pageID)
	}
	page, err := s.WikiDataSvc.GetPage(ctx, wikiID, pageID)
	if err != nil {
		return nil, "", nil, err
	}

	return page, page.BodyHTML, nil, nil
}

// wikiExportConfluenceNotes says which of a page's links Confluence's importer leaves as their text
func wikiExportConfluenceNotes(title string, converted wikiexport.ConfluenceResult) []wikiexport.Note {
	var notes []wikiexport.Note
	if converted.PageLinks > 0 {
		notes = append(notes, wikiexport.Note{Page: title, What: fmt.Sprintf("%d links to pages, left as their text", converted.PageLinks)})
	}
	if converted.Files > 0 {
		notes = append(notes, wikiexport.Note{Page: title, What: fmt.Sprintf("%d links to files, left as their text", converted.Files)})
	}

	return notes
}

func wikiExportProperties(page *thunderdome.WikiPage) wikiexport.Properties {
	props := wikiexport.Properties{
		Owner: page.OwnerName, ReviewBy: page.ReviewBy, Verification: page.Verification.Status,
	}
	for _, label := range page.Labels {
		props.Labels = append(props.Labels, label.Name)
	}

	return props
}

// wikiExportNotes says what of a page the export for a tool doesn't carry
func wikiExportNotes(page *thunderdome.WikiPage, lost []string) []wikiexport.Note {
	var notes []wikiexport.Note
	note := func(what string) { notes = append(notes, wikiexport.Note{Page: page.Title, What: what}) }
	if len(lost) > 0 {
		note("formatting Markdown has no way to say: " + strings.Join(lost, ", "))
	}
	if page.Decision != nil {
		note("the fields of its decision record")
	}
	if page.Runbook != nil {
		note("the steps of its runbook as steps, which are kept as its text")
	}
	if len(embed.Links(page.BodyHTML)) > 0 {
		note("its embeds, which are kept as their links")
	}

	return notes
}

// startWikiExport sends the headers of the zip, named after what is in it and the tool it is for
func startWikiExport(w http.ResponseWriter, name string, target string) {
	name = strings.TrimSpace(unsafeFileName.ReplaceAllString(name, "-"))
	if target != wikiexport.TargetMarkdown {
		name += "-" + target
	}
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(exportTimeout))
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name + ".zip"}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
}

// handleWikiExport downloads a wiki, or a page and those below it, as a zip of Markdown files
//
//	@Summary		Export Wiki as Zip
//	@Description	download the wiki, or the page named in the pageId query parameter and those below it, as a zip with
//	@Description	a Markdown file for each page, in folders that follow the tree. Each file begins with the page's title
//	@Description	and icon as front matter. Rich text pages are converted to Markdown as their own download is, the
//	@Description	images and files the pages use are in the _assets folder, and links in the pages are pointed at them
//	@Description	and at each other. The format query parameter shapes the zip for a tool: notion is Markdown with each
//	@Description	page's title as its first heading, confluence is the folder of HTML files Confluence's HTML importer
//	@Description	makes a space of, a file for each page and a folder of its images beside it, without the tree, which the
//	@Description	importer can't read. Either says what was left out, in _export-summary.md or on a page of the space.
//	@Description	html is a static site that needs no app: a file of HTML for each page with a navigation tree,
//	@Description	breadcrumbs and links between pages, an index.html to start from, and the images, files and
//	@Description	stylesheet in _assets. Blocks such as work item tables are a snapshot of what the person can see.
//	@Description	A person can make 10 of these in 15 minutes.
//	@Description	Pages the person can't read are left out. The zip is written as it is made, and what would take
//	@Description	up more than 1 GiB is refused. Anyone who can read the wiki can export a page, only its admins the
//	@Description	whole wiki.
//	@Tags			wiki
//	@Produce		application/zip
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			pageId			query		string	false	"the page to export with those below it, the whole wiki without"
//	@Param			format			query		string	false	"the tool to shape the zip for, plain Markdown without"	Enums(notion, confluence, html)
//	@Success		200				{file}		file
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		429				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/export [get]
//	@Router			/teams/{teamId}/wiki/export [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/export [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/export [get]
//	@Router			/organizations/{orgId}/wiki/export [get]
func (s *Service) handleWikiExport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		ctx := r.Context()
		target := r.URL.Query().Get("format")
		if !wikiexport.ValidTarget(target) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiExportFormatInvalid.Error()))
			return
		}
		rootID := r.URL.Query().Get("pageId")
		if rootID != "" {
			if err := validate.Var(rootID, "uuid"); err != nil {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrWikiPageInvalid.Error()))
				return
			}
		} else if !access.admin {
			s.wikiFailure(w, r, "export wiki", thunderdome.ErrWikiPageForbidden)
			return
		}

		wikiID, err := s.WikiDataSvc.WikiID(ctx, access.scope)
		if err == nil && wikiID == "" {
			err = thunderdome.ErrWikiPageNotFound
		}
		var pages []*thunderdome.WikiPageSummary
		if err == nil {
			pages, err = s.WikiDataSvc.ListPages(ctx, wikiID)
		}
		if err != nil {
			s.wikiFailure(w, r, "export wiki", err)
			return
		}
		if target == wikiexport.TargetHTML {
			s.exportWikiSite(w, r, wikiID, pages, rootID)
			return
		}
		entries := wikiexport.LayoutAs(pages, rootID, wikiexport.Ext(target))
		space := ""
		if target == wikiexport.TargetConfluence {
			space = "wiki"
			if rootID != "" && len(entries) > 0 {
				space = entries[0].Page.Title
			}
			space = wikiexport.SpaceName(space)
			entries = wikiexport.LayoutConfluence(pages, rootID, space)
		}
		if len(entries) == 0 {
			s.wikiFailure(w, r, "export wiki", thunderdome.ErrWikiPageNotFound)
			return
		}

		// what it would take is known before anything is sent, as a zip cut short can't be told from a whole one by
		// the person downloading it. Pages are read again as they are written, as holding them all would take as
		// much as the limit.
		total := int64(0)
		refs := make(map[string]bool)
		var refIDs []string
		var notes []wikiexport.Note
		// Confluence's importer wants each page's images in a folder of its own, so an image is in the zip once for
		// each page that shows it
		pageRefs := make(map[string][]string)
		for _, entry := range entries {
			page, source, lost, err := s.wikiExportSource(ctx, wikiID, entry.Page.ID, target)
			if err != nil {
				s.wikiFailure(w, r, "export wiki", err)
				return
			}
			if target != wikiexport.TargetMarkdown {
				notes = append(notes, wikiExportNotes(page, lost)...)
			}
			total += int64(len(source))
			if target == wikiexport.TargetConfluence {
				// only to count what its links leave as text
				converted, err := wikiexport.ConfluencePage(source, wikiexport.Properties{}, "", nil)
				if err != nil {
					s.wikiFailure(w, r, "export wiki", err)
					return
				}
				notes = append(notes, wikiExportConfluenceNotes(page.Title, converted)...)
				pageRefs[entry.Page.ID] = wikiexport.FileRefs(source)
			}
			for _, id := range wikiexport.FileRefs(source) {
				if !refs[id] {
					refs[id] = true
					refIDs = append(refIDs, id)
				}
			}
		}
		files, err := s.WikiDataSvc.ExportFiles(ctx, wikiID, refIDs)
		if err != nil {
			s.wikiFailure(w, r, "export wiki", err)
			return
		}
		paths := wikiexport.Paths{Pages: make(map[string]string, len(entries)), Files: make(map[string]string, len(files))}
		images := make(map[string]*thunderdome.WikiExportFile)
		for _, file := range files {
			paths.Files[file.ID] = wikiexport.FilePath(file)
			if target != wikiexport.TargetConfluence {
				total += file.Size
			} else if file.Image {
				images[file.ID] = file
			}
		}
		for _, ids := range pageRefs {
			seen := make(map[string]bool, len(ids))
			for _, id := range ids {
				if file, ok := images[id]; ok && !seen[id] {
					seen[id] = true
					total += file.Size
				}
			}
		}
		if total > thunderdome.WikiExportMaxBytes {
			web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, thunderdome.ErrWikiExportTooLarge.Error()))
			return
		}
		for _, entry := range entries {
			paths.Pages[entry.Page.ID] = entry.Path
		}

		fileName := "wiki"
		if rootID != "" {
			fileName = entries[0].Page.Title
		}
		startWikiExport(w, fileName, target)

		if target == wikiexport.TargetConfluence {
			err = s.writeConfluenceExport(ctx, w, wikiID, space, entries, images, notes)
		} else {
			err = s.writeWikiExport(ctx, w, wikiID, target, entries, files, paths, notes)
		}
		if err != nil {
			// the status is sent, so all that can be done is to leave the zip without its end, which can't be opened
			s.Logger.Ctx(ctx).Error("write wiki export error", zap.Error(err),
				zap.String("path", web.SanitizeForLogs(r.URL.Path)))
		}
	}
}

// wikiExportFileData gets the bytes of an image or file
func (s *Service) wikiExportFileData(ctx context.Context, wikiID string, file *thunderdome.WikiExportFile) ([]byte, error) {
	if file.Image {
		image, err := s.WikiDataSvc.GetImage(ctx, wikiID, file.ID)
		if err != nil {
			return nil, err
		}
		return image.Data, nil
	}
	_, data, err := s.WikiDataSvc.GetAttachment(ctx, wikiID, file.ID)

	return data, err
}

// writeWikiExport writes the pages, then the images and files they use, one at a time
func (s *Service) writeWikiExport(ctx context.Context, w http.ResponseWriter, wikiID string, target string,
	entries []wikiexport.Entry, files []*thunderdome.WikiExportFile, paths wikiexport.Paths, notes []wikiexport.Note,
) error {
	archive := zip.NewWriter(w)
	for _, entry := range entries {
		page, source, _, err := s.wikiExportSource(ctx, wikiID, entry.Page.ID, target)
		if err != nil {
			return err
		}
		out, err := archive.Create(entry.Path)
		if err != nil {
			return err
		}
		var text string
		switch target {
		case wikiexport.TargetNotion:
			text = wikiexport.NotionHeading(page.Title, page.Icon, wikiExportProperties(page)) +
				wikiexport.Rewrite(source, entry.Path, paths)
		default:
			text = wikiexport.FrontMatter(page.Title, page.Icon) + wikiexport.Rewrite(source, entry.Path, paths)
		}
		if _, err := out.Write([]byte(text)); err != nil {
			return err
		}
	}
	if target == wikiexport.TargetNotion {
		out, err := archive.Create(wikiexport.SummaryFile)
		if err != nil {
			return err
		}
		if _, err := out.Write([]byte(wikiexport.Summary(target, notes))); err != nil {
			return err
		}
	}

	for _, file := range files {
		data, err := s.wikiExportFileData(ctx, wikiID, file)
		if err != nil {
			return err
		}
		out, err := archive.Create(paths.Files[file.ID])
		if err != nil {
			return err
		}
		if _, err := out.Write(data); err != nil {
			return err
		}
	}

	return archive.Close()
}

// writeConfluenceExport writes the folder Confluence's HTML importer makes a space of: a file for each page, the images
// it shows in a folder named like it, and a page that says what was left out
func (s *Service) writeConfluenceExport(ctx context.Context, w http.ResponseWriter, wikiID string, space string,
	entries []wikiexport.Entry, images map[string]*thunderdome.WikiExportFile, notes []wikiexport.Note,
) error {
	names := make(map[string]string, len(images))
	for id, file := range images {
		names[id] = path.Base(wikiexport.FilePath(file))
	}
	archive := zip.NewWriter(w)
	for _, entry := range entries {
		page, source, _, err := s.wikiExportSource(ctx, wikiID, entry.Page.ID, wikiexport.TargetConfluence)
		if err != nil {
			return err
		}
		dir := wikiexport.MediaDir(entry.Path)
		converted, err := wikiexport.ConfluencePage(source, wikiExportProperties(page), path.Base(dir), names)
		if err != nil {
			return err
		}
		out, err := archive.Create(entry.Path)
		if err != nil {
			return err
		}
		if _, err := out.Write([]byte(converted.HTML)); err != nil {
			return err
		}
		for _, id := range converted.Images {
			image, err := s.WikiDataSvc.GetImage(ctx, wikiID, id)
			if err != nil {
				return err
			}
			out, err := archive.Create(dir + "/" + names[id])
			if err != nil {
				return err
			}
			if _, err := out.Write(image.Data); err != nil {
				return err
			}
		}
	}

	out, err := archive.Create(space + "/" + wikiexport.ConfluenceSummaryTitle + ".html")
	if err != nil {
		return err
	}
	if _, err := out.Write([]byte(wikiexport.SummaryHTML(notes))); err != nil {
		return err
	}

	return archive.Close()
}

package wikiapi

import (
	"archive/zip"
	"context"
	"io"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiexport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// wikiSiteData reads pages and what their blocks show for a static site, all as the person exporting may see them
type wikiSiteData struct {
	s      *Service
	ctx    context.Context
	wikiID string
	// userID is who "me" is in a block, viewerID who access is checked for, empty for a global admin
	userID   string
	viewerID string
}

// log keeps why a block is shown as unavailable, as the export goes on without it
func (d wikiSiteData) log(err error) {
	if err != nil {
		d.s.Logger.Ctx(d.ctx).Warn("wiki site export block error", zap.Error(err), zap.String("wiki_id", d.wikiID))
	}
}

func (d wikiSiteData) Items(query thunderdome.WikiEmbedQuery) ([]*thunderdome.WikiEmbeddedItem, error) {
	if !d.s.Config.FeatureProject {
		return nil, thunderdome.ErrWikiEmbedProject
	}
	query.UserID = d.userID
	items, err := d.s.WikiDataSvc.EmbeddedItems(d.ctx, d.wikiID, d.viewerID, query)
	d.log(err)

	return items, err
}

func (d wikiSiteData) Report(query thunderdome.WikiReportQuery) ([]*thunderdome.WikiReportRow, error) {
	query.UserID = d.userID
	rows, err := d.s.WikiDataSvc.ReportPages(d.ctx, d.wikiID, query)
	d.log(err)

	return rows, err
}

func (d wikiSiteData) Decisions(query thunderdome.WikiDecisionQuery) ([]*thunderdome.WikiDecisionRow, error) {
	rows, err := d.s.WikiDataSvc.DecisionLog(d.ctx, d.wikiID, query)
	d.log(err)

	return rows, err
}

func (d wikiSiteData) Include(pageID string) (*thunderdome.WikiPage, error) {
	return d.s.WikiDataSvc.GetPage(d.ctx, d.wikiID, pageID)
}

// page reads a page with the work items it names that the person can open
func (d wikiSiteData) page(pageID string) (*thunderdome.WikiPage, error) {
	page, err := d.s.WikiDataSvc.GetPage(d.ctx, d.wikiID, pageID)
	if err != nil || !d.s.Config.FeatureProject {
		return page, err
	}
	page.Items, err = d.s.WikiDataSvc.LinkedItems(d.ctx, pageID, d.viewerID)

	return page, err
}

// exportWikiSite downloads the pages as a static site. The caller has checked who may ask for them.
func (s *Service) exportWikiSite(w http.ResponseWriter, r *http.Request, wikiID string,
	pages []*thunderdome.WikiPageSummary, rootID string,
) {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	data := wikiSiteData{s: s, ctx: ctx, wikiID: wikiID, userID: userID, viewerID: web.ViewerID(r)}

	site := wikiexport.NewSite("Wiki", pages, rootID)
	if len(site.Entries) == 0 {
		s.wikiFailure(w, r, "export wiki", thunderdome.ErrWikiPageNotFound)
		return
	}
	name := "wiki"
	if rootID != "" {
		name = site.Entries[0].Page.Title
	}
	// rendering every page reads what its blocks show, which is more work than the other exports
	if s.ExportLimiter != nil && !s.ExportLimiter.Allow(userID, time.Now()) {
		web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
		return
	}

	// as for the other exports, what it would take is known before anything is sent
	total := int64(len(wikiexport.SiteStyle))
	seen := make(map[string]bool)
	var refIDs []string
	refs := func(body string) {
		for _, id := range wikiexport.FileRefs(body) {
			if !seen[id] {
				seen[id] = true
				refIDs = append(refIDs, id)
			}
		}
	}
	included := make(map[string]bool)
	for _, entry := range site.Entries {
		page, err := s.WikiDataSvc.GetPage(ctx, wikiID, entry.Page.ID)
		if err != nil {
			s.wikiFailure(w, r, "export wiki", err)
			return
		}
		total += int64(len(page.BodyHTML) + len(site.Nav(entry)))
		refs(page.BodyHTML)
		refs(page.Cover)
		// a page shown within another brings its images, whether or not it is exported itself
		for _, id := range wikiexport.IncludedPages(page.BodyHTML) {
			if included[id] {
				continue
			}
			included[id] = true
			// one that can't be read is shown as unavailable
			if other, err := data.Include(id); err == nil {
				total += int64(len(other.BodyHTML))
				refs(other.BodyHTML)
			}
		}
	}
	files, err := s.WikiDataSvc.ExportFiles(ctx, wikiID, refIDs)
	if err != nil {
		s.wikiFailure(w, r, "export wiki", err)
		return
	}
	for _, file := range files {
		site.Paths.Files[file.ID] = wikiexport.FilePath(file)
		total += file.Size
	}
	if total > thunderdome.WikiExportMaxBytes {
		web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, thunderdome.ErrWikiExportTooLarge.Error()))
		return
	}

	startWikiExport(w, name, wikiexport.TargetHTML)
	if err := s.writeWikiSite(w, data, site, files); err != nil {
		// as with the other exports, the zip is left without its end, which can't be opened
		s.Logger.Ctx(ctx).Error("write wiki export error", zap.Error(err),
			zap.String("path", web.SanitizeForLogs(r.URL.Path)))
	}
}

// writeWikiSite writes the pages, the index and stylesheet, then the images and files, one at a time
func (s *Service) writeWikiSite(w io.Writer, data wikiSiteData, site *wikiexport.Site,
	files []*thunderdome.WikiExportFile,
) error {
	archive := zip.NewWriter(w)
	write := func(path string, content []byte) error {
		out, err := archive.Create(path)
		if err != nil {
			return err
		}
		_, err = out.Write(content)

		return err
	}

	// what the blocks of pages bring isn't known until they are written, so it is held to the limit here too
	written := 0
	for _, entry := range site.Entries {
		page, err := data.page(entry.Page.ID)
		if err != nil {
			return err
		}
		document, err := site.Document(entry, page, data)
		if err != nil {
			return err
		}
		if written += len(document); written > thunderdome.WikiExportMaxBytes {
			return thunderdome.ErrWikiExportTooLarge
		}
		if err := write(entry.Path, []byte(document)); err != nil {
			return err
		}
	}
	if err := write(wikiexport.IndexFile, []byte(site.Index())); err != nil {
		return err
	}
	if err := write(wikiexport.StyleFile, wikiexport.SiteStyle); err != nil {
		return err
	}
	for _, file := range files {
		content, err := s.wikiExportFileData(data.ctx, data.wikiID, file)
		if err != nil {
			return err
		}
		if err := write(site.Paths.Files[file.ID], content); err != nil {
			return err
		}
	}

	return archive.Close()
}

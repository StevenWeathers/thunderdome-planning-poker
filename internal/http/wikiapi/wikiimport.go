package wikiapi

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/connection"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// wikiImportMaxBytes is the largest export that is imported
	wikiImportMaxBytes = 200 << 20
	// wikiImportTimeout is how long receiving and importing one may take
	wikiImportTimeout = 10 * time.Minute
)

// wikiImportStore keeps the images and files of an import as those uploaded to the wiki are kept
type wikiImportStore struct {
	s      *Service
	scope  thunderdome.WikiScope
	wikiID string
	userID string
	// address is that of the wiki's API, which images and files are read under
	address       string
	maxImageBytes int64
}

func (i *wikiImportStore) Image(ctx context.Context, data []byte) (string, error) {
	image, err := thunderdome.NewProjectImage(data)
	if err != nil || !i.s.Config.FeatureProjectImageUploads {
		return "", wikiimport.ErrSkip
	}
	id, err := i.s.WikiDataSvc.CreateImage(ctx, i.scope, i.wikiID, i.userID, image, i.maxImageBytes)
	if errors.Is(err, thunderdome.ErrImageQuotaReached) {
		return "", wikiimport.ErrSkip
	}
	if err != nil {
		return "", err
	}

	return i.address + "/files/" + id, nil
}

func (i *wikiImportStore) File(ctx context.Context, name string, data []byte) (string, error) {
	if !i.s.Config.FeatureProjectAttachments {
		return "", wikiimport.ErrSkip
	}
	// the bytes have to be the kind of file the name says, as when one is uploaded
	file, err := thunderdome.NewItemAttachmentFile(name, data, i.s.Config.AttachmentMaxBytes)
	if err != nil {
		return "", wikiimport.ErrSkip
	}
	id, err := i.s.WikiDataSvc.CreateAttachment(ctx, i.scope, i.wikiID, i.userID, file,
		i.s.Config.ProjectAttachmentsMaxBytes)
	if errors.Is(err, thunderdome.ErrAttachmentQuotaReached) || errors.Is(err, thunderdome.ErrAttachmentsUnavailable) {
		return "", wikiimport.ErrSkip
	}
	if err != nil {
		return "", err
	}

	return i.address + "/attachments/" + id, nil
}

// wikiAddresses are where the owner's wiki is in the API, under which images and files are read, and in the app,
// under which pages are
func wikiAddresses(r *http.Request, scope thunderdome.WikiScope) (api string, app string) {
	orgID, departmentID := r.PathValue("orgId"), r.PathValue("departmentId")
	switch {
	case scope.ProjectID != "":
		return "/api/projects/" + scope.ProjectID + "/wiki", "/projects/" + scope.ProjectID + "/wiki"
	case scope.TeamID != "":
		// a team's images keep their address when it moves to another department
		app = "/team/" + scope.TeamID + "/wiki"
		if orgID != "" {
			above := "/organization/" + orgID
			if departmentID != "" {
				above += "/department/" + departmentID
			}
			app = above + app
		}
		return "/api/teams/" + scope.TeamID + "/wiki", app
	case scope.DepartmentID != "":
		return "/api/organizations/" + orgID + "/departments/" + scope.DepartmentID + "/wiki",
			"/organization/" + orgID + "/department/" + scope.DepartmentID + "/wiki"
	}

	return "/api/organizations/" + scope.OrganizationID + "/wiki", "/organization/" + scope.OrganizationID + "/wiki"
}

// handleWikiConfluenceImport adds the pages of a Confluence space, exported as HTML, to a wiki
//
//	@Summary		Import Confluence Export
//	@Description	adds the pages of a Confluence space exported as HTML to the wiki, keeping their tree, links between
//	@Description	them, images and attached files. The zip is sent as the request body. Images and files of a type or size
//	@Description	the wiki doesn't take, or that there is no room for, are left out and counted. Only for admins of the
//	@Description	wiki's owner, and when subscriptions are on, only for subscribed owners.
//	@Tags			wiki
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			export			body		string	true	"the export's zip"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiImportResult}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/confluence [post]
//	@Router			/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/wiki/import/confluence [post]
func (s *Service) handleWikiConfluenceImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// before reading the body, which can be large
		access, ok := s.wikiImportRequest(w, r, pathName)
		if !ok {
			return
		}
		export, cleanup, ok := readImportZip(s, w, r, wikiimport.ErrNotExport, wikiimport.OpenExport)
		if !ok {
			return
		}
		defer cleanup()

		s.importWikiPages(w, r, access, nil, export)
	}
}

type wikiConnectionImportBody struct {
	ConnectionID string `json:"connectionId" validate:"required,uuid"`
	SpaceKey     string `json:"spaceKey" validate:"required,max=255"`
} //	@name	http.wikiConnectionImportBody

// handleWikiConnectionImport adds the pages of a space read over a connection to a wiki
//
//	@Summary		Import Confluence Space
//	@Description	adds the pages of a space, read with the user's own Confluence connection, to the wiki, keeping their
//	@Description	tree, links between them, images and attached files, as an import of an export does. Only for admins of
//	@Description	the wiki's owner, and when subscriptions are on, only for subscribed owners. API keys can't be used.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string						false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string						false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's wiki"
//	@Param			import			body		wikiConnectionImportBody	true	"the connection and space"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiImportResult}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		409				{object}	http.standardJsonResponse{}
//	@Failure		413				{object}	http.standardJsonResponse{}
//	@Failure		503				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/connection [post]
//	@Router			/teams/{teamId}/wiki/import/connection [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/connection [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/connection [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/connection [post]
//	@Router			/organizations/{orgId}/wiki/import/connection [post]
func (s *Service) handleWikiConnectionImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiImportRequest(w, r, pathName)
		if !ok {
			return
		}
		var body wikiConnectionImportBody
		if !connection.ReadBody(w, r, &body) {
			return
		}
		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(time.Now().Add(wikiImportTimeout))
		ctx, cancel := context.WithTimeout(r.Context(), wikiImportTimeout)
		defer cancel()
		r = r.WithContext(ctx)

		source, err := s.IntegrationSvc.ReadSpace(ctx, connection.Actor(ctx), body.ConnectionID, body.SpaceKey,
			thunderdome.WikiPagesMax)
		if errors.Is(err, wikiimport.ErrTooLarge) {
			s.wikiImportFailure(w, r, err)
			return
		}
		if err != nil {
			connection.Failure(s.Logger, w, r, "handleWikiConnectionImport", err)
			return
		}

		s.importWikiPages(w, r, access, nil, source)
	}
}

// wikiImportRequest confirms that an import may be made of the wiki, before anything large is read, answering for
// itself when it may not
func (s *Service) wikiImportRequest(w http.ResponseWriter, r *http.Request, pathName string) (wikiAccess, bool) {
	access, ok := s.wikiRequest(w, r, pathName)
	if !ok {
		return access, false
	}
	if !access.admin {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrWikiPageForbidden.Error()))
		return access, false
	}
	paid, err := s.hasPaidWikiFeatures(r, access.scope)
	if err != nil {
		s.wikiFailure(w, r, "import wiki pages", err)
		return access, false
	}
	if !paid {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
		return access, false
	}

	return access, true
}

// importWikiPages saves what a source holds to the wiki, and answers with what was brought across
func (s *Service) importWikiPages(w http.ResponseWriter, r *http.Request, access wikiAccess, under *string,
	source wikiimport.Source,
) {
	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)

	wikiID, err := s.WikiDataSvc.EnsureWiki(ctx, access.scope)
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return
	}
	existing, err := s.WikiDataSvc.ListPages(ctx, wikiID)
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return
	}
	maxImageBytes, err := s.wikiImagesLimit(r, access.scope)
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return
	}
	api, app := wikiAddresses(r, access.scope)
	store := &wikiImportStore{
		s: s, scope: access.scope, wikiID: wikiID, userID: userID,
		address: s.Config.PathPrefix + api, maxImageBytes: maxImageBytes,
	}

	pages, result, err := wikiimport.Build(ctx, source, store, wikiimport.Options{
		MaxPages:     thunderdome.WikiPagesMax - len(existing),
		MaxFileBytes: s.Config.AttachmentMaxBytes,
		PagePath:     func(pageID string) string { return s.Config.PathPrefix + app + "/" + pageID },
	})
	if err == nil {
		err = s.WikiDataSvc.ImportPages(ctx, wikiID, userID, under, pages)
	}
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return
	}
	s.Logger.Ctx(ctx).Info("wiki pages imported", zap.String("wiki_id", wikiID), zap.Int("pages", result.Pages))

	web.Success(w, http.StatusOK, result, nil)
}

func (s *Service) wikiImportFailure(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, wikiimport.ErrNotExport):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wikiimport.ErrNotExport.Error()))
	case errors.Is(err, wikiimport.ErrNotNotionExport):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wikiimport.ErrNotNotionExport.Error()))
	case errors.Is(err, wikiimport.ErrNotionToken):
		connection.Failure(s.Logger, w, r, "import wiki pages", thunderdome.ErrConnectionUnauthorized)
	case errors.Is(err, wikiimport.ErrNotionPage):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, wikiimport.ErrNotionPage.Error()))
	case errors.Is(err, wikiimport.ErrUnavailable):
		s.Logger.Ctx(r.Context()).Info("wiki import source unavailable", zap.Error(err))
		web.Failure(w, http.StatusServiceUnavailable, web.Errorf(web.EINVALID, wikiimport.ErrUnavailable.Error()))
	case errors.Is(err, thunderdome.ErrConnectionUnauthorized):
		connection.Failure(s.Logger, w, r, "import wiki pages", err)
	case errors.Is(err, wikiimport.ErrTooLarge), errors.As(err, &tooLarge):
		web.Failure(w, http.StatusRequestEntityTooLarge, web.Errorf(web.EINVALID, wikiimport.ErrTooLarge.Error()))
	case errors.Is(err, thunderdome.ErrProjectArchived):
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "import wiki pages", err)
	default:
		s.wikiFailure(w, r, "import wiki pages", err)
	}
}

// readImportZip receives the zip an import is made from, as the request body, and opens it. cleanup removes it from
// disk, and is to be called when the import is done with. It answers for itself when the zip can't be read.
func readImportZip[T any](s *Service, w http.ResponseWriter, r *http.Request, invalid error,
	open func(io.ReaderAt, int64) (T, error),
) (export T, cleanup func(), ok bool) {
	// other sites can't send either type without the browser asking first
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (mediaType != "application/zip" && mediaType != "application/octet-stream") {
		s.wikiImportFailure(w, r, invalid)
		return export, nil, false
	}

	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(wikiImportTimeout))
	_ = rc.SetWriteDeadline(time.Now().Add(wikiImportTimeout))

	// kept on disk while it is read, not in memory
	upload, err := os.CreateTemp("", "wiki-import-*.zip")
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return export, nil, false
	}
	cleanup = func() {
		_ = upload.Close()
		_ = os.Remove(upload.Name())
	}
	size, err := io.Copy(upload, http.MaxBytesReader(w, r.Body, wikiImportMaxBytes))
	if err == nil {
		export, err = open(upload, size)
	}
	if err != nil {
		cleanup()
		s.wikiImportFailure(w, r, err)
		return export, nil, false
	}

	return export, cleanup, true
}

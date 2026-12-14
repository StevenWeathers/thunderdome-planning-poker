package http

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"time"

	"go.uber.org/zap"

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
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.WikiImportResult}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		413				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/confluence [post]
//	@Router			/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/confluence [post]
//	@Router			/organizations/{orgId}/wiki/import/confluence [post]
func (s *Service) handleWikiConfluenceImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		if !access.admin {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, thunderdome.ErrWikiPageForbidden.Error()))
			return
		}
		// before reading the body, which can be large
		paid, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "import confluence export", err)
			return
		}
		if !paid {
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}
		// other sites can't send either type without the browser asking first
		mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || (mediaType != "application/zip" && mediaType != "application/octet-stream") {
			s.wikiImportFailure(w, r, wikiimport.ErrNotExport)
			return
		}

		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(time.Now().Add(wikiImportTimeout))
		_ = rc.SetWriteDeadline(time.Now().Add(wikiImportTimeout))

		// kept on disk while it is read, not in memory
		upload, err := os.CreateTemp("", "wiki-import-*.zip")
		if err != nil {
			s.wikiImportFailure(w, r, err)
			return
		}
		defer func() {
			_ = upload.Close()
			_ = os.Remove(upload.Name())
		}()
		size, err := io.Copy(upload, http.MaxBytesReader(w, r.Body, wikiImportMaxBytes))
		if err != nil {
			s.wikiImportFailure(w, r, err)
			return
		}
		export, err := wikiimport.OpenExport(upload, size)
		if err != nil {
			s.wikiImportFailure(w, r, err)
			return
		}

		s.importWikiPages(w, r, access, export)
	}
}

// importWikiPages saves what a source holds to the wiki, and answers with what was brought across
func (s *Service) importWikiPages(w http.ResponseWriter, r *http.Request, access wikiAccess, source wikiimport.Source) {
	ctx := r.Context()
	userID, _ := ctx.Value(contextKeyUserID).(string)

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
		err = s.WikiDataSvc.ImportPages(ctx, wikiID, userID, pages)
	}
	if err != nil {
		s.wikiImportFailure(w, r, err)
		return
	}
	s.Logger.Ctx(ctx).Info("wiki pages imported", zap.String("wiki_id", wikiID), zap.Int("pages", result.Pages))

	s.Success(w, r, http.StatusOK, result, nil)
}

func (s *Service) wikiImportFailure(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, wikiimport.ErrNotExport):
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, wikiimport.ErrNotExport.Error()))
	case errors.Is(err, wikiimport.ErrTooLarge), errors.As(err, &tooLarge):
		s.Failure(w, r, http.StatusRequestEntityTooLarge, Errorf(EINVALID, wikiimport.ErrTooLarge.Error()))
	case errors.Is(err, thunderdome.ErrProjectArchived):
		s.workItemFailure(w, r, "import wiki pages", err)
	default:
		s.wikiFailure(w, r, "import wiki pages", err)
	}
}

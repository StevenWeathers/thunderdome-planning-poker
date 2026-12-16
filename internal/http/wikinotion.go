package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/wikiimport"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const (
	// wikiNotionBodyMax is the largest request that names pages to import, which holds a token and their IDs
	wikiNotionBodyMax = 64 << 10
	// notionInterval is how long to wait between requests to Notion, which limits them to an average of three a second
	notionInterval = 350 * time.Millisecond
)

// wikiParent reads the page that an import goes under, nil for the top of the wiki
func (s *Service) wikiParent(w http.ResponseWriter, r *http.Request, id string) (*string, bool) {
	if id == "" {
		return nil, true
	}
	if _, err := uuid.Parse(id); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, thunderdome.ErrWikiParentInvalid.Error()))
		return nil, false
	}

	return &id, true
}

// handleWikiNotionImport adds the pages of a Notion export to a wiki
//
//	@Summary		Import Notion Export
//	@Description	adds the pages of a Notion export, of Markdown and CSV or of HTML, to the wiki, under the page chosen
//	@Description	or at its top. The page tree, images and files they hold, links between them and the properties of
//	@Description	database pages are kept. Databases and what can't be brought across are left out and counted. Pages are
//	@Description	only added, and nothing already in the wiki is changed. The zip is sent as the request body. For anyone who
//	@Description	can change the wiki, and not needing a subscription.
//	@Tags			wiki
//	@Accept			octet-stream
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's wiki"
//	@Param			parentId		query		string	false	"the page to import under, the top of the wiki when left out"
//	@Param			export			body		string	true	"the export's zip"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.WikiImportResult}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		413				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/notion [post]
//	@Router			/teams/{teamId}/wiki/import/notion [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/notion [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/notion [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/notion [post]
//	@Router			/organizations/{orgId}/wiki/import/notion [post]
func (s *Service) handleWikiNotionImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// before reading the body, which can be large
		access, ok := s.wikiRequest(w, r, pathName)
		if !ok {
			return
		}
		under, ok := s.wikiParent(w, r, r.URL.Query().Get("parentId"))
		if !ok {
			return
		}
		export, cleanup, ok := readImportZip(s, w, r, wikiimport.ErrNotNotionExport, wikiimport.OpenNotion)
		if !ok {
			return
		}
		defer cleanup()
		defer export.Close()

		s.importWikiPages(w, r, access, under, export)
	}
}

type wikiNotionPagesBody struct {
	Token string `json:"token" validate:"required,min=10,max=500"`
}

type wikiNotionImportBody struct {
	Token    string   `json:"token" validate:"required,min=10,max=500"`
	PageIDs  []string `json:"pageIds" validate:"required,min=1,max=100,dive,uuid"`
	ParentID string   `json:"parentId" validate:"omitempty,uuid"`
}

// wikiNotionRequest confirms that a wiki may be imported into from Notion's API, which needs a subscription where the
// instance requires one, answering for itself when it may not
func (s *Service) wikiNotionRequest(w http.ResponseWriter, r *http.Request, pathName string, body any) (wikiAccess, bool) {
	access, ok := s.wikiRequest(w, r, pathName)
	if !ok {
		return access, false
	}
	paid, err := s.hasPaidWikiFeatures(r, access.scope)
	if err != nil {
		s.wikiFailure(w, r, "import wiki pages from notion", err)
		return access, false
	}
	if !paid {
		s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
		return access, false
	}

	// the token is in the body, which is kept out of every log
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, wikiNotionBodyMax))
	if err := decoder.Decode(body); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, wikiimport.ErrNotionToken.Error()))
		return access, false
	}
	if err := validate.Struct(body); err != nil {
		s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
		return access, false
	}

	return access, true
}

func (s *Service) notionAPI(ctx context.Context, token string) *wikiimport.NotionAPI {
	base, interval := wikiimport.NotionAPIURL, notionInterval
	if s.notionAPIURL != "" {
		base, interval = s.notionAPIURL, 0
	}

	return wikiimport.NewNotionAPI(ctx, token, base, interval)
}

// handleWikiNotionPages lists the pages that a Notion integration can read, to be chosen to import
//
//	@Summary		List Notion Pages
//	@Description	lists the pages that the Notion integration whose token is sent can read. The token is used for this
//	@Description	request only, and isn't stored or logged. Only for those who can change the wiki, and when subscriptions
//	@Description	are on, only for subscribed owners.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string				false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string				false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string				false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string				false	"the organization ID, for an organization's wiki"
//	@Param			notion			body		wikiNotionPagesBody	true	"the integration's token"
//	@Success		200				{object}	standardJsonResponse{data=[]wikiimport.NotionPage}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		503				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/notion/pages [post]
//	@Router			/teams/{teamId}/wiki/import/notion/pages [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/notion/pages [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/notion/pages [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/notion/pages [post]
//	@Router			/organizations/{orgId}/wiki/import/notion/pages [post]
func (s *Service) handleWikiNotionPages(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body wikiNotionPagesBody
		if _, ok := s.wikiNotionRequest(w, r, pathName, &body); !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), wikiImportTimeout)
		defer cancel()

		pages, err := s.notionAPI(ctx, body.Token).Search()
		if err != nil {
			s.wikiImportFailure(w, r, err)
			return
		}

		s.Success(w, r, http.StatusOK, pages, nil)
	}
}

// handleWikiNotionAPIImport adds pages read from Notion to a wiki
//
//	@Summary		Import Notion Pages
//	@Description	adds the pages chosen, and those under them, read from Notion with the token of the user's own
//	@Description	integration, to the wiki under the page chosen or at its top. The token is used for this request only,
//	@Description	and isn't stored or logged. Images and files Notion keeps are copied, links between the pages are
//	@Description	kept, and databases and what can't be brought across are left out and counted. Pages are only added,
//	@Description	and nothing already in the wiki is changed. Only for those who can change the wiki, and when
//	@Description	subscriptions are on, only for subscribed owners.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's wiki"
//	@Param			notion			body		wikiNotionImportBody	true	"the token, the pages and where they go"
//	@Success		200				{object}	standardJsonResponse{data=thunderdome.WikiImportResult}
//	@Failure		400				{object}	standardJsonResponse{}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		409				{object}	standardJsonResponse{}
//	@Failure		413				{object}	standardJsonResponse{}
//	@Failure		503				{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/import/notion/api [post]
//	@Router			/teams/{teamId}/wiki/import/notion/api [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/import/notion/api [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/import/notion/api [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/import/notion/api [post]
//	@Router			/organizations/{orgId}/wiki/import/notion/api [post]
func (s *Service) handleWikiNotionAPIImport(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body wikiNotionImportBody
		access, ok := s.wikiNotionRequest(w, r, pathName, &body)
		if !ok {
			return
		}
		under, ok := s.wikiParent(w, r, body.ParentID)
		if !ok {
			return
		}
		rc := http.NewResponseController(w)
		_ = rc.SetWriteDeadline(time.Now().Add(wikiImportTimeout))
		ctx, cancel := context.WithTimeout(r.Context(), wikiImportTimeout)
		defer cancel()
		r = r.WithContext(ctx)

		source := s.notionAPI(ctx, body.Token)
		source.Choose(body.PageIDs)
		s.importWikiPages(w, r, access, under, source)
	}
}

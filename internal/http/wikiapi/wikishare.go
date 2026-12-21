package wikiapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiShareResponse struct {
	// Token is empty when the page has no public link
	Token string `json:"token"`
	// Subpages is whether the link covers the pages below the page too
	Subpages bool `json:"subpages"`
	// Locked is set while an admin has locked public sharing, when a link isn't served and none can be made
	Locked bool `json:"locked"`
	// LockReason is why it was locked
	LockReason string `json:"lockReason"`
} //	@name	http.wikiShareResponse

type wikiShareRequestBody struct {
	// Subpages makes the link cover the pages below the page too, those added later included
	Subpages bool `json:"subpages"`
} //	@name	http.wikiShareRequestBody

// handleGetWikiShare gets the token of a wiki page's public link
//
//	@Summary		Get Wiki Page Share
//	@Description	gets the token of a page's public link, empty when it has none. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiShareResponse}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/share [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/share [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/share [get]
func (s *Service) handleGetWikiShare(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		share, err := s.WikiDataSvc.GetPageShare(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki share", err)
			return
		}

		response := wikiShareResponse{Token: share.Token, Subpages: share.Subpages}
		if share.Lock != nil {
			response.Locked, response.LockReason = true, share.Lock.Reason
		}
		web.Success(w, http.StatusOK, response, nil)
	}
}

// handleWikiShareCreate gives a wiki page a public link
//
//	@Summary		Share Wiki Page
//	@Description	gives a page a link that anyone who has it can read, without signing in. It shows the page as it is
//	@Description	now saved, with its images, and nothing else of the wiki; with subpages, also the pages below it as they
//	@Description	are read, so ones added later are included and ones moved out or deleted are not. A new link replaces the
//	@Description	old one. Admins of the owner only, and it must be subscribed when subscriptions are on. Refused with
//	@Description	PUBLIC_LINK_LOCKED while an admin has locked public sharing of the page.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string					false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string					false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string					false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string					false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string					true	"the page ID"
//	@Param			share			body		wikiShareRequestBody	false	"whether the link covers the sub pages too"
//	@Success		200				{object}	http.standardJsonResponse{data=wikiShareResponse}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/share [post]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/share [post]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/share [post]
func (s *Service) handleWikiShareCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		paid, err := s.hasPaidWikiFeatures(r, access.scope)
		if err != nil {
			s.wikiFailure(w, r, "check wiki subscription", err)
			return
		}
		if !paid {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}
		// a request without a body is for the page alone, as it was before sub pages
		var body wikiShareRequestBody
		if r.ContentLength != 0 && !s.wikiBody(w, r, &body) {
			return
		}
		token, err := s.WikiDataSvc.CreatePageShare(r.Context(), wikiID, pageID, body.Subpages)
		if err != nil {
			s.wikiFailure(w, r, "share wiki page", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		s.Logger.Ctx(r.Context()).Info("wiki page shared by public link",
			zap.String("wiki_page_id", pageID), zap.Bool("subpages", body.Subpages),
			zap.String("session_user_id", userID))

		web.Success(w, http.StatusOK, wikiShareResponse{Token: token, Subpages: body.Subpages}, nil)
	}
}

// handleWikiShareDelete takes a wiki page's public link away
//
//	@Summary		Stop Sharing Wiki Page
//	@Description	takes a page's public link away, so that it no longer works. Admins of the owner only.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/share [delete]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/share [delete]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/share [delete]
func (s *Service) handleWikiShareDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		if err := s.WikiDataSvc.DeletePageShare(r.Context(), wikiID, pageID); err != nil {
			s.wikiFailure(w, r, "stop sharing wiki page", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		s.Logger.Ctx(r.Context()).Info("wiki page public link removed",
			zap.String("wiki_page_id", pageID), zap.String("session_user_id", userID))

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// sharedWikiPage gets the page of a public link, or the sub page its route names, made fit for a reader without an
// account, along with the IDs of the files it shows. It answers for itself when it can't, without logging the address,
// which holds the token.
func (s *Service) sharedWikiPage(w http.ResponseWriter, r *http.Request) (
	page *thunderdome.SharedWikiPage, files map[string]bool, ok bool,
) {
	// neither kept nor listed, as the link can be taken away at any time
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	token := r.PathValue("token")
	page, err := s.WikiDataSvc.GetSharedPage(r.Context(), token, r.PathValue("pageId"))
	if err == nil && page.ProjectID != "" && !s.Config.FeatureProject {
		err = thunderdome.ErrWikiPageNotFound
	}
	if errors.Is(err, thunderdome.ErrWikiPageNotFound) {
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrWikiPageNotFound.Error()))
		return nil, nil, false
	}
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("get shared wiki page error", zap.Error(err))
		web.Failure(w, http.StatusInternalServerError, err)
		return nil, nil, false
	}

	files = make(map[string]bool)
	filesPath := s.Config.PathPrefix + "/api/shared/wiki-pages/" + token
	if page.ID != page.RootID {
		filesPath += "/pages/" + page.ID
	}
	fileURL := func(fileID string) string {
		files[fileID] = true
		return filesPath + "/files/" + fileID
	}
	// a link to a page of the tree leads to it, and one to any other page is its text
	covered := make(map[string]bool, len(page.Tree))
	for _, summary := range page.Tree {
		covered[summary.ID] = true
	}
	pageURL := func(pageID string) string {
		switch {
		case !covered[pageID]:
			return ""
		case pageID == page.RootID:
			return s.Config.PathPrefix + "/shared/wiki/" + token
		default:
			return s.Config.PathPrefix + "/shared/wiki/" + token + "/" + pageID
		}
	}
	page.BodyHTML = sanitize.PublicPageIn(page.BodyHTML, fileURL, pageURL)
	page.Embeds = s.wikiEmbeds(page.BodyHTML)
	if !strings.HasPrefix(page.Cover, "color:") {
		page.Cover = sanitize.PublicImage(page.Cover, fileURL)
	}

	return page, files, true
}

// handleGetSharedWikiPage gets a wiki page by the token of its public link
//
//	@Summary		Get Shared Wiki Page
//	@Description	gets a page by the token of its public link, for anyone who has it. Links into the app become their
//	@Description	text, and nothing says who wrote the page. For a link that covers sub pages it also lists the pages
//	@Description	below it, and links to those lead to them.
//	@Tags			wiki
//	@Produce		json
//	@Param			token	path		string	true	"the share token"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SharedWikiPage}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/wiki-pages/{token} [get]
//	@Router			/shared/wiki-pages/{token}/pages/{pageId} [get]
func (s *Service) handleGetSharedWikiPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _, ok := s.sharedWikiPage(w, r)
		if !ok {
			return
		}

		web.Success(w, http.StatusOK, page, nil)
	}
}

// handleGetSharedWikiFile gets an image of a wiki page by the token of its public link
//
//	@Summary		Get Shared Wiki Page Image
//	@Description	gets an image that the page of a public link shows, and no other
//	@Tags			wiki
//	@Produce		image/png,image/jpeg,image/gif,image/webp
//	@Param			token	path		string	true	"the share token"
//	@Param			fileId	path		string	true	"the image ID"
//	@Success		200		{file}		binary
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/wiki-pages/{token}/files/{fileId} [get]
//	@Router			/shared/wiki-pages/{token}/pages/{pageId}/files/{fileId} [get]
func (s *Service) handleGetSharedWikiFile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, files, ok := s.sharedWikiPage(w, r)
		if !ok {
			return
		}
		fileID := r.PathValue("fileId")
		if !files[fileID] {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		}
		image, err := s.WikiDataSvc.GetImage(r.Context(), page.WikiID, fileID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get shared wiki image", err)
			return
		}

		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(web.ImageTransferTimeout))
		w.Header().Set("Content-Type", image.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(image.Data)
	}
}

type wikiShareSettingsRequestBody struct {
	// AdminOnly has only admins add pages under a page whose public link covers its sub pages
	AdminOnly bool `json:"adminOnly"`
} //	@name	http.wikiShareSettingsRequestBody

// handleGetWikiShareSettings gets the settings of a wiki's public links
//
//	@Summary		Get Wiki Public Link Settings
//	@Description	gets whether only admins of the owner may add pages under a page whose public link covers its sub
//	@Description	pages
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiShareSettings}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/share/settings [get]
//	@Router			/teams/{teamId}/wiki/share/settings [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/share/settings [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/share/settings [get]
//	@Router			/organizations/{orgId}/wiki/share/settings [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/share/settings [get]
func (s *Service) handleGetWikiShareSettings(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, false)
		if !ok {
			return
		}
		settings, err := s.WikiDataSvc.GetShareSettings(r.Context(), wikiID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki share settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleWikiShareSettingsUpdate changes the settings of a wiki's public links
//
//	@Summary		Update Wiki Public Link Settings
//	@Description	sets whether only admins of the owner may add pages under a page whose public link covers its sub
//	@Description	pages, by making, moving or copying them there. Others are then refused with WIKI_SHARED_ADMIN_ONLY.
//	@Description	Admins of the owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string							false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string							false	"the department ID, for a department's wiki"
//	@Param			settings		body		wikiShareSettingsRequestBody	true	"the settings"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/share/settings [put]
//	@Router			/teams/{teamId}/wiki/share/settings [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/wiki/share/settings [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/wiki/share/settings [put]
//	@Router			/organizations/{orgId}/wiki/share/settings [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/share/settings [put]
func (s *Service) handleWikiShareSettingsUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, ok := s.wikiLabelsRequest(w, r, pathName, true)
		if !ok {
			return
		}
		var body wikiShareSettingsRequestBody
		if !s.wikiBody(w, r, &body) {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WikiDataSvc.SetShareSettings(r.Context(), wikiID,
			thunderdome.WikiShareSettings{AdminOnly: body.AdminOnly}); err != nil {
			s.wikiFailure(w, r, "update wiki share settings", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("wiki public link settings updated", zap.String("wiki_id", wikiID),
			zap.Bool("admin_only", body.AdminOnly), zap.String("session_user_id", userID))

		web.Success(w, http.StatusOK, nil, nil)
	}
}

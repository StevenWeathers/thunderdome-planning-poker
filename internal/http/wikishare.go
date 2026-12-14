package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type wikiShareResponse struct {
	// Token is empty when the page has no public link
	Token string `json:"token"`
}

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
//	@Success		200				{object}	standardJsonResponse{data=wikiShareResponse}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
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
		token, err := s.WikiDataSvc.GetPageShare(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki share", err)
			return
		}

		s.Success(w, r, http.StatusOK, wikiShareResponse{Token: token}, nil)
	}
}

// handleWikiShareCreate gives a wiki page a public link
//
//	@Summary		Share Wiki Page
//	@Description	gives a page a link that anyone who has it can read, without signing in. It shows the page as it is
//	@Description	now saved, with its images, and nothing else of the wiki. A new link replaces the old one. Admins of
//	@Description	the owner only, and it must be subscribed when subscriptions are on.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	standardJsonResponse{data=wikiShareResponse}
//	@Failure		403				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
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
			s.Failure(w, r, http.StatusForbidden, Errorf(EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
			return
		}
		token, err := s.WikiDataSvc.CreatePageShare(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "share wiki page", err)
			return
		}
		userID, _ := r.Context().Value(contextKeyUserID).(string)
		s.Logger.Ctx(r.Context()).Info("wiki page shared by public link",
			zap.String("wiki_page_id", pageID), zap.String("session_user_id", userID))

		s.Success(w, r, http.StatusOK, wikiShareResponse{Token: token}, nil)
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
//	@Success		200				{object}	standardJsonResponse{}
//	@Failure		404				{object}	standardJsonResponse{}
//	@Failure		500				{object}	standardJsonResponse{}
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
		userID, _ := r.Context().Value(contextKeyUserID).(string)
		s.Logger.Ctx(r.Context()).Info("wiki page public link removed",
			zap.String("wiki_page_id", pageID), zap.String("session_user_id", userID))

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// sharedWikiPage gets the page of a public link, made fit for a reader without an account, along with the IDs of the
// files it shows. It answers for itself when it can't, without logging the address, which holds the token.
func (s *Service) sharedWikiPage(w http.ResponseWriter, r *http.Request) (
	page *thunderdome.SharedWikiPage, files map[string]bool, ok bool,
) {
	// neither kept nor listed, as the link can be taken away at any time
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	token := r.PathValue("token")
	page, err := s.WikiDataSvc.GetSharedPage(r.Context(), token)
	if err == nil && page.ProjectID != "" && !s.Config.FeatureProject {
		err = thunderdome.ErrWikiPageNotFound
	}
	if errors.Is(err, thunderdome.ErrWikiPageNotFound) {
		s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrWikiPageNotFound.Error()))
		return nil, nil, false
	}
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("get shared wiki page error", zap.Error(err))
		s.Failure(w, r, http.StatusInternalServerError, err)
		return nil, nil, false
	}

	files = make(map[string]bool)
	fileURL := func(fileID string) string {
		files[fileID] = true
		return s.Config.PathPrefix + "/api/shared/wiki-pages/" + token + "/files/" + fileID
	}
	page.BodyHTML = sanitize.PublicPage(page.BodyHTML, fileURL)
	if !strings.HasPrefix(page.Cover, "color:") {
		page.Cover = sanitize.PublicImage(page.Cover, fileURL)
	}

	return page, files, true
}

// handleGetSharedWikiPage gets a wiki page by the token of its public link
//
//	@Summary		Get Shared Wiki Page
//	@Description	gets a page by the token of its public link, for anyone who has it. Links into the app become their
//	@Description	text, and nothing says who wrote the page.
//	@Tags			wiki
//	@Produce		json
//	@Param			token	path		string	true	"the share token"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.SharedWikiPage}
//	@Failure		404		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Router			/shared/wiki-pages/{token} [get]
func (s *Service) handleGetSharedWikiPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, _, ok := s.sharedWikiPage(w, r)
		if !ok {
			return
		}

		s.Success(w, r, http.StatusOK, page, nil)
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
//	@Failure		404		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Router			/shared/wiki-pages/{token}/files/{fileId} [get]
func (s *Service) handleGetSharedWikiFile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, files, ok := s.sharedWikiPage(w, r)
		if !ok {
			return
		}
		fileID := r.PathValue("fileId")
		if !files[fileID] {
			s.Failure(w, r, http.StatusNotFound, Errorf(ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		}
		image, err := s.WikiDataSvc.GetImage(r.Context(), page.WikiID, fileID)
		if err != nil {
			s.workItemFailure(w, r, "get shared wiki image", err)
			return
		}

		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(imageTransferTimeout))
		w.Header().Set("Content-Type", image.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(image.Data)
	}
}

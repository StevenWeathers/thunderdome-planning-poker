package wikiapi

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetWikiRestriction gets who a wiki page is restricted to
//
//	@Summary		Get Wiki Page Restriction
//	@Description	gets whether only some can read or change a page, and who they are. The page is also held to the
//	@Description	restrictions of the pages above it, the nearest of which is given as inherited. Its owner and the admins of
//	@Description	the wiki's owner can always read and change it.
//	@Tags			wiki
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string	false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string	false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string	true	"the page ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiRestriction}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/restriction [get]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/restriction [get]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/restriction [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/restriction [get]
func (s *Service) handleGetWikiRestriction(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		restriction, err := s.WikiDataSvc.GetPageRestriction(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page restriction", err)
			return
		}

		web.Success(w, http.StatusOK, restriction, nil)
	}
}

// handleWikiRestrictionSet restricts who can read and change a wiki page
//
//	@Summary		Restrict Wiki Page
//	@Description	limits who can read a page, or who can change it, to the people listed along with its owner and the
//	@Description	admins of the wiki's owner. The pages below it are held to it too, and can only narrow it further. A
//	@Description	page that can't be read by someone is not found by them, in the page tree, search, changes, notices or
//	@Description	anywhere else. Restricting who can read a page ends its public link and those of the pages below it,
//	@Description	and a restricted page can't be given one, or be made a template. Sending a restricted page to another
//	@Description	wiki takes its restriction with it, and a page restricted by one above it can't be sent. The people
//	@Description	must be able to read the wiki. Setting a restriction needs a subscription when subscriptions are on,
//	@Description	lifting one doesn't. Admins of the owner and the page's owner only.
//	@Tags			wiki
//	@Accept			json
//	@Produce		json
//	@Param			projectId		path		string								false	"the project ID, for a project's wiki"
//	@Param			teamId			path		string								false	"the team ID, for a team's wiki"
//	@Param			orgId			path		string								false	"the organization ID, for an organization's or department's wiki"
//	@Param			departmentId	path		string								false	"the department ID, for a department's wiki"
//	@Param			pageId			path		string								true	"the page ID"
//	@Param			restriction		body		thunderdome.WikiRestrictionInput	true	"who the page is restricted to"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.WikiRestriction}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/wiki/pages/{pageId}/restriction [put]
//	@Router			/teams/{teamId}/wiki/pages/{pageId}/restriction [put]
//	@Router			/organizations/{orgId}/wiki/pages/{pageId}/restriction [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/wiki/pages/{pageId}/restriction [put]
func (s *Service) handleWikiRestrictionSet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		access, wikiID, pageID, ok := s.wikiPage(w, r, pathName)
		if !ok {
			return
		}
		var body thunderdome.WikiRestrictionInput
		if body.People = make([]thunderdome.WikiRestrictionPersonInput, 0); !s.wikiBody(w, r, &body) {
			return
		}
		if err := body.Validate(); err != nil {
			s.wikiFailure(w, r, "validate wiki page restriction", err)
			return
		}
		if body.Restricted() {
			paid, err := s.hasPaidWikiFeatures(r, access.scope)
			if err != nil {
				s.wikiFailure(w, r, "check wiki subscription", err)
				return
			}
			if !paid {
				web.Failure(w, http.StatusForbidden,
					web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))
				return
			}
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WikiDataSvc.SetPageRestriction(r.Context(), wikiID, pageID, userID, access.admin, body); err != nil {
			s.wikiFailure(w, r, "set wiki page restriction", err)
			return
		}
		s.Logger.Ctx(r.Context()).Info("wiki page restriction set",
			zap.String("wiki_page_id", pageID), zap.Bool("read_restricted", body.ReadRestricted),
			zap.Bool("edit_restricted", body.EditRestricted), zap.Int("people", len(body.People)),
			zap.String("session_user_id", userID))

		restriction, err := s.WikiDataSvc.GetPageRestriction(r.Context(), wikiID, pageID)
		if err != nil {
			s.wikiFailure(w, r, "get wiki page restriction", err)
			return
		}

		web.Success(w, http.StatusOK, restriction, nil)
	}
}

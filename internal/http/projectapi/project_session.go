package projectapi

import (
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// projectCanUse reports whether a project's sessions may use a scale or template: it is public, or it belongs to the
// project's team, or it is not a team's and belongs to the project's organization.
func projectCanUse(scope *thunderdome.ProjectScope, isPublic bool, organizationID string, teamID string) bool {
	if isPublic {
		return true
	}
	if teamID != "" {
		return teamID == scope.TeamID
	}

	return organizationID != "" && organizationID == scope.OrganizationID
}

// projectScope gets the scope of the project in the path, writing the failure response when it can't
func (s *Service) projectScope(w http.ResponseWriter, r *http.Request) (*thunderdome.ProjectScope, string, bool) {
	ids, ok := web.PathIDs(w, r, "projectId")
	if !ok {
		return nil, "", false
	}

	scope, err := s.ProjectDataSvc.GetProjectScope(r.Context(), ids[0])
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "get project scope", err, zap.String("project_id", ids[0]))
		return nil, "", false
	}

	return scope, ids[0], true
}

// linkProjectSession links an existing session to the project. Only a facilitator of the session may link it, as
// doing so shows it to everyone on the project. A facilitator who may now only watch the session can't, as a role on
// the project would let them take part again.
func (s *Service) linkProjectSession(w http.ResponseWriter, r *http.Request, pathName string,
	sessionType thunderdome.SessionType,
	confirmFacilitator func(sessionID string, userID string) error,
	associate func(projectID string, sessionID string) error,
) {
	ids, ok := web.PathIDs(w, r, "projectId", pathName)
	if !ok {
		return
	}
	ctx := r.Context()
	userID := ctx.Value(web.ContextKeyUserID).(string)

	if ctx.Value(web.ContextKeyUserType).(string) != thunderdome.AdminUserType {
		if err := confirmFacilitator(ids[1], userID); err != nil {
			s.Logger.Ctx(ctx).Warn("linkProjectSession denied", zap.Error(err), zap.String("project_id", ids[0]),
				zap.String(pathName, ids[1]), zap.String("session_user_id", userID))
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}
	}

	if !s.Guard.ConfirmParticipantRequest(w, r, sessionType, ids[1]) {
		return
	}

	if err := associate(ids[0], ids[1]); err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "link project session", err, zap.String("project_id", ids[0]),
			zap.String(pathName, ids[1]))
		return
	}

	web.Success(w, http.StatusOK, nil, nil)
}

// handleGetProjectEstimationScales gets the private estimation scales the project's sessions may use
//
//	@Summary		Get Project Estimation Scales
//	@Description	get the estimation scales of the project's team and organization
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		query		string	false	"include this project team's"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.EstimationScale}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/estimation-scales [get]
func (s *Service) handleGetProjectEstimationScales() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		scope, projectID, ok := s.projectSessionScope(w, r)
		if !ok {
			return
		}

		scales := make([]*thunderdome.EstimationScale, 0)
		var errs []error
		if scope.TeamID != "" {
			teamScales, _, err := s.PokerDataSvc.GetTeamEstimationScales(ctx, scope.TeamID, 1000, 0)
			scales, errs = append(scales, teamScales...), append(errs, err)
		}
		if scope.OrganizationID != "" {
			orgScales, _, err := s.PokerDataSvc.GetOrganizationEstimationScales(ctx, scope.OrganizationID, 1000, 0)
			scales, errs = append(scales, orgScales...), append(errs, err)
		}
		if err := errors.Join(errs...); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project estimation scales", err, zap.String("project_id", projectID))
			return
		}

		web.Success(w, http.StatusOK, scales, nil)
	}
}

// handleGetProjectRetroTemplates gets the private retro templates the project's retros may use
//
//	@Summary		Get Project Retro Templates
//	@Description	get the retro templates of the project's team and organization
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			teamId		query		string	false	"include this project team's"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RetroTemplate}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/retro-templates [get]
func (s *Service) handleGetProjectRetroTemplates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		scope, projectID, ok := s.projectSessionScope(w, r)
		if !ok {
			return
		}

		templates := make([]*thunderdome.RetroTemplate, 0)
		var errs []error
		if scope.TeamID != "" {
			teamTemplates, err := s.RetroTemplateDataSvc.GetTemplatesByTeam(ctx, scope.TeamID)
			templates, errs = append(templates, teamTemplates...), append(errs, err)
		}
		if scope.OrganizationID != "" {
			orgTemplates, err := s.RetroTemplateDataSvc.GetTemplatesByOrganization(ctx, scope.OrganizationID)
			templates, errs = append(templates, orgTemplates...), append(errs, err)
		}
		if err := errors.Join(errs...); err != nil {
			failure.Reporter{Logger: s.Logger}.Project(w, r, "get project retro templates", err, zap.String("project_id", projectID))
			return
		}

		web.Success(w, http.StatusOK, templates, nil)
	}
}

// listLinkableSessions responds with a page of the sessions the session user can link to the project
func (s *Service) listLinkableSessions(w http.ResponseWriter, r *http.Request, kind thunderdome.ProjectSessionKind) {
	ids, ok := web.PathIDs(w, r, "projectId")
	if !ok {
		return
	}
	userID := r.Context().Value(web.ContextKeyUserID).(string)
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	limit, offset := web.LimitOffset(r)

	sessions, count, err := s.ProjectDataSvc.GetLinkableSessions(r.Context(), kind, ids[0], userID, search, limit, offset)
	if err != nil {
		failure.Reporter{Logger: s.Logger}.Project(w, r, "get linkable sessions", err, zap.String("project_id", ids[0]),
			zap.String("session_kind", string(kind)))
		return
	}

	web.Success(w, http.StatusOK, sessions, &web.Pagination{Count: count, Offset: offset, Limit: limit})
}

// handleGetLinkableProjectPoker gets the Planning Poker games the session user can link to the project
//
//	@Summary		Get Linkable Project Planning Poker Games
//	@Description	get the Planning Poker games the session user facilitates that aren't on the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			search		query		string	false	"only names containing this text"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectSession}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/linkable-poker [get]
func (s *Service) handleGetLinkableProjectPoker() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.listLinkableSessions(w, r, thunderdome.ProjectSessionPoker)
	}
}

// handleGetLinkableProjectRetros gets the retros the session user can link to the project
//
//	@Summary		Get Linkable Project Retros
//	@Description	get the retros the session user facilitates that aren't on the project
//	@Param			withoutSprint	query	bool	false	"instead those without a sprint, on the project or not"
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			search		query		string	false	"only names containing this text"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectSession}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/linkable-retros [get]
func (s *Service) handleGetLinkableProjectRetros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := thunderdome.ProjectSessionRetro
		if r.URL.Query().Get("withoutSprint") == "true" {
			kind = thunderdome.ProjectSessionSprintlessRetro
		}
		s.listLinkableSessions(w, r, kind)
	}
}

// handleGetLinkableProjectStoryboards gets the storyboards the session user can link to the project
//
//	@Summary		Get Linkable Project Storyboards
//	@Description	get the storyboards the session user facilitates that aren't on the project
//	@Tags			project
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			search		query		string	false	"only names containing this text"
//	@Param			limit		query		int		false	"Max number of results to return"
//	@Param			offset		query		int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectSession}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/linkable-storyboards [get]
func (s *Service) handleGetLinkableProjectStoryboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.listLinkableSessions(w, r, thunderdome.ProjectSessionStoryboard)
	}
}

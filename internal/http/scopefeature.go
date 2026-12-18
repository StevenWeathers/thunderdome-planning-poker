package http

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// scopeFeaturePathNames are the path values naming what hides features, by its kind
var scopeFeaturePathNames = map[thunderdome.ScopeFeatureKind]string{
	thunderdome.ScopeFeatureOrganization: "orgId",
	thunderdome.ScopeFeatureDepartment:   "departmentId",
	thunderdome.ScopeFeatureTeam:         "teamId",
	// projects run peer reviews, and hide no features this way
	thunderdome.ReviewScopeProject: "projectId",
}

// handleGetScopeFeatures gets the features hidden for a team, department or organization
//
//	@Summary		Get Hidden Features
//	@Description	lists the features the team has hidden itself, and those it inherits hidden from its department and
//	@Description	organization. Hiding only removes a feature from navigation, dashboard cards, create buttons and
//	@Description	landing sections of the app. Its data is kept and its endpoints keep working, so the API does not
//	@Description	refuse a hidden feature, shoutouts aside, which it no longer serves or takes. The same is done for an organization at `/organizations/{orgId}/features`, a
//	@Description	department at `/organizations/{orgId}/departments/{departmentId}/features`, and a team within an
//	@Description	organization or department at their paths. Everything is visible until it is hidden. Users of the
//	@Description	team, department or organization only.
//	@Tags			team
//	@Produce		json
//	@Param			teamId	path		string	true	"the team ID"
//	@Success		200		{object}	standardJsonResponse{data=thunderdome.ScopeFeatureSettings}
//	@Failure		400		{object}	standardJsonResponse{}
//	@Failure		500		{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/features [get]
func (s *Service) handleGetScopeFeatures(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, scopeFeaturePathNames[kind])
		if !ok {
			return
		}

		settings, err := s.ScopeFeatureDataSvc.GetScopeFeatures(r.Context(), kind, ids[0])
		if err != nil {
			s.Logger.Ctx(r.Context()).Error("get hidden features error", zap.Error(err),
				zap.String("kind", string(kind)), zap.String("id", ids[0]))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, settings, nil)
	}
}

// handleSetScopeFeatures sets which features a team, department or organization hides
//
//	@Summary		Set Hidden Features
//	@Description	sets which features the team hides: poker, retro, storyboard, checkin, healthCheck,
//	@Description	workingAgreement, directory, availability, roadmaps, services, initiatives, objectives, wiki,
//	@Description	projects, shoutouts, privateFeedback and reviews. What its department or organization hides stays hidden, whatever is set here. This only
//	@Description	hides them from the app, their data is kept and their endpoints keep working, shoutouts and private
//	@Description	feedback aside, which can no longer be given there. The same is done for an
//	@Description	organization and a department at their `/features` paths. Admins only.
//	@Tags			team
//	@Accept			json
//	@Produce		json
//	@Param			teamId		path		string								true	"the team ID"
//	@Param			features	body		thunderdome.ScopeFeatureSettings	true	"the features hidden"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ScopeFeatureSettings}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/features [put]
func (s *Service) handleSetScopeFeatures(kind thunderdome.ScopeFeatureKind) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, scopeFeaturePathNames[kind])
		if !ok {
			return
		}
		body := thunderdome.ScopeFeatureSettings{}
		if !s.decodeBody(w, r, &body) {
			return
		}
		if err := body.Normalize(); err != nil {
			s.Failure(w, r, http.StatusBadRequest, Errorf(EINVALID, err.Error()))
			return
		}

		ctx := r.Context()
		if err := s.ScopeFeatureDataSvc.SetScopeFeatures(ctx, kind, ids[0], body.Hidden); err != nil {
			s.Logger.Ctx(ctx).Error("set hidden features error", zap.Error(err),
				zap.String("kind", string(kind)), zap.String("id", ids[0]))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		settings, err := s.ScopeFeatureDataSvc.GetScopeFeatures(ctx, kind, ids[0])
		if err != nil {
			s.Logger.Ctx(ctx).Error("get hidden features error", zap.Error(err),
				zap.String("kind", string(kind)), zap.String("id", ids[0]))
			s.Failure(w, r, http.StatusInternalServerError, err)
			return
		}

		s.Success(w, r, http.StatusOK, settings, nil)
	}
}

// registerScopeFeatureRoutes serves the features organizations, departments and teams hide
func (s *Service) registerScopeFeatureRoutes(router *http.ServeMux, prefix string) {
	orgPath := prefix + "/api/organizations/{orgId}/features"
	router.Handle("GET "+orgPath, s.userOnly(s.orgUserOnly(s.handleGetScopeFeatures(thunderdome.ScopeFeatureOrganization))))
	router.Handle("PUT "+orgPath, s.userOnly(s.orgAdminOnly(s.handleSetScopeFeatures(thunderdome.ScopeFeatureOrganization))))

	deptPath := prefix + "/api/organizations/{orgId}/departments/{departmentId}/features"
	router.Handle("GET "+deptPath, s.userOnly(s.departmentUserOnly(s.handleGetScopeFeatures(thunderdome.ScopeFeatureDepartment))))
	router.Handle("PUT "+deptPath, s.userOnly(s.departmentAdminOnly(s.handleSetScopeFeatures(thunderdome.ScopeFeatureDepartment))))

	for _, teamPath := range []string{
		"/api/teams/{teamId}",
		"/api/organizations/{orgId}/teams/{teamId}",
		"/api/organizations/{orgId}/departments/{departmentId}/teams/{teamId}",
	} {
		path := prefix + teamPath + "/features"
		router.Handle("GET "+path, s.userOnly(s.teamUserOnly(s.handleGetScopeFeatures(thunderdome.ScopeFeatureTeam))))
		router.Handle("PUT "+path, s.userOnly(s.teamUserOnly(s.teamAdminOnly(s.handleSetScopeFeatures(thunderdome.ScopeFeatureTeam)))))
	}
}

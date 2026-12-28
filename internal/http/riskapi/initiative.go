package riskapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type riskInitiativeLink struct {
	InitiativeID string `json:"initiativeId" validate:"required,uuid"`
} //	@name	riskapi.riskInitiativeLink

// handleInitiatives lists the initiatives a risk is linked to
//
//	@Summary		Get Risk Initiatives
//	@Description	get the initiatives a risk is linked to that you can view
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskInitiatives}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/initiatives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/initiatives [get]
//	@Router			/teams/{teamId}/risks/{riskId}/initiatives [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/initiatives [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/initiatives [get]
//	@Router			/projects/{projectId}/risks/{riskId}/initiatives [get]
func (s *Service) handleInitiatives(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		links, err := s.RiskDataSvc.ListRiskInitiatives(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "list risk initiatives", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleInitiativeCandidates searches the initiatives that may be linked to a risk
//
//	@Summary		Search Risk Initiative Candidates
//	@Description	search the initiatives you can view that may be linked to a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Param			search	query		string	false	"part of the title"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.RiskInitiative}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/initiative-candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/initiative-candidates [get]
//	@Router			/teams/{teamId}/risks/{riskId}/initiative-candidates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/initiative-candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/initiative-candidates [get]
//	@Router			/projects/{projectId}/risks/{riskId}/initiative-candidates [get]
func (s *Service) handleInitiativeCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		found, err := s.RiskDataSvc.ListRiskInitiativeCandidates(r.Context(), owner, actor(r, pathName), id,
			r.URL.Query().Get("search"))
		if err != nil {
			s.failure(w, r, "search risk initiatives", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleInitiativeLink links an initiative to a risk
//
//	@Summary		Link Risk Initiative
//	@Description	link an initiative to a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string				true	"the risk ID"
//	@Param			link	body		riskInitiativeLink	true	"the initiative"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/initiatives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/initiatives [post]
//	@Router			/teams/{teamId}/risks/{riskId}/initiatives [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/initiatives [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/initiatives [post]
//	@Router			/projects/{projectId}/risks/{riskId}/initiatives [post]
func (s *Service) handleInitiativeLink(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		var link riskInitiativeLink
		if !web.DecodeValid(w, r, &link) {
			return
		}

		if err := s.RiskDataSvc.LinkRiskInitiative(r.Context(), owner, actor(r, pathName), id,
			link.InitiativeID); err != nil {
			s.failure(w, r, "link risk initiative", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeUnlink unlinks an initiative from a risk
//
//	@Summary		Unlink Risk Initiative
//	@Description	unlink an initiative from a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId			path		string	true	"the risk ID"
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/initiatives/{initiativeId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/initiatives/{initiativeId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/initiatives/{initiativeId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/initiatives/{initiativeId} [delete]
func (s *Service) handleInitiativeUnlink(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}

		if err := s.RiskDataSvc.UnlinkRiskInitiative(r.Context(), owner, actor(r, pathName), id, ids[0]); err != nil {
			s.failure(w, r, "unlink risk initiative", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

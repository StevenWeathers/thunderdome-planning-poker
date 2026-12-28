package strategy

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type initiativeRiskBody struct {
	RiskID string `json:"riskId" validate:"required,uuid"`
} //	@name	strategy.initiativeRiskBody

// handleGetInitiativeRisks lists the risks linked to an initiative
//
//	@Summary		Get Initiative Risks
//	@Description	get the risks linked to an initiative that you can view
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.RiskRef}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/risks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/risks [get]
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/risks [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/risks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/risks [get]
func (s *Service) handleGetInitiativeRisks(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}

		risks, err := s.InitiativeDataSvc.ListInitiativeRisks(r.Context(), scope, access.ItemViewer(r), ids[0])
		if err != nil {
			s.initiativeFailure(w, r, "list initiative risks", err)
			return
		}

		web.Success(w, http.StatusOK, risks, nil)
	}
}

// handleInitiativeRiskAdd links a risk to an initiative
//
//	@Summary		Link Initiative Risk
//	@Description	link a risk registered with the owner or below it to an initiative
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string				true	"the initiative ID"
//	@Param			link			body		initiativeRiskBody	true	"the risk"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/risks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/risks [post]
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/risks [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/risks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/risks [post]
func (s *Service) handleInitiativeRiskAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId")
		if !ok {
			return
		}
		var body initiativeRiskBody
		if !web.DecodeValid(w, r, &body) {
			return
		}

		err := s.InitiativeDataSvc.LinkInitiativeRisk(r.Context(), scope, access.ItemViewer(r), ids[0], body.RiskID)
		if err != nil {
			s.initiativeFailure(w, r, "link initiative risk", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleInitiativeRiskRemove unlinks a risk from an initiative
//
//	@Summary		Unlink Initiative Risk
//	@Description	unlink a risk from an initiative
//	@Tags			initiative
//	@Produce		json
//	@Param			initiativeId	path		string	true	"the initiative ID"
//	@Param			riskId			path		string	true	"the risk ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/initiatives/{initiativeId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/initiatives/{initiativeId}/risks/{riskId} [delete]
//	@Router			/teams/{teamId}/initiatives/{initiativeId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/initiatives/{initiativeId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/initiatives/{initiativeId}/risks/{riskId} [delete]
func (s *Service) handleInitiativeRiskRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.initiativeScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "initiativeId", "riskId")
		if !ok {
			return
		}

		err := s.InitiativeDataSvc.UnlinkInitiativeRisk(r.Context(), scope, access.ItemViewer(r), ids[0], ids[1])
		if err != nil {
			s.initiativeFailure(w, r, "unlink initiative risk", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

package riskapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// riskItemLink is the work item to link
type riskItemLink struct {
	ItemID string `json:"itemId" validate:"required,uuid"`
} //	@name	riskapi.riskItemLink

// handleItems lists the work items a risk links
//
//	@Summary		List Risk Work Items
//	@Description	list the work items a risk links that the caller can open, with a count of those they can not
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskItems}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/items [get]
//	@Router			/teams/{teamId}/risks/{riskId}/items [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/items [get]
//	@Router			/projects/{projectId}/risks/{riskId}/items [get]
func (s *Service) handleItems(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		items, err := s.RiskDataSvc.ListRiskItems(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "list risk items", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleItemCandidates searches the work items a risk may link
//
//	@Summary		List Risk Work Item Candidates
//	@Description	search the work items the caller may link to a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Param			q		query		string	false	"part of a key or title"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.RiskItem}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/item-candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/item-candidates [get]
//	@Router			/teams/{teamId}/risks/{riskId}/item-candidates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/item-candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/item-candidates [get]
//	@Router			/projects/{projectId}/risks/{riskId}/item-candidates [get]
func (s *Service) handleItemCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		items, err := s.RiskDataSvc.ListRiskItemCandidates(r.Context(), owner, actor(r, pathName), id,
			r.URL.Query().Get("q"))
		if err != nil {
			s.failure(w, r, "list risk item candidates", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleItemLink links a work item to a risk
//
//	@Summary		Link Risk Work Item
//	@Description	link a work item to a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string			true	"the risk ID"
//	@Param			item	body		riskItemLink	true	"the work item"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/items [post]
//	@Router			/teams/{teamId}/risks/{riskId}/items [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/items [post]
//	@Router			/projects/{projectId}/risks/{riskId}/items [post]
func (s *Service) handleItemLink(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		var link riskItemLink
		if !web.DecodeValid(w, r, &link) {
			return
		}

		if err := s.RiskDataSvc.LinkRiskItem(r.Context(), owner, actor(r, pathName), id, link.ItemID); err != nil {
			s.failure(w, r, "link risk item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleItemUnlink unlinks a work item from a risk
//
//	@Summary		Unlink Risk Work Item
//	@Description	unlink a work item from a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Param			itemId	path		string	true	"the work item ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/items/{itemId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/items/{itemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/items/{itemId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId}/items/{itemId} [delete]
func (s *Service) handleItemUnlink(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "itemId")
		if !ok {
			return
		}

		if err := s.RiskDataSvc.UnlinkRiskItem(r.Context(), owner, actor(r, pathName), id, ids[0]); err != nil {
			s.failure(w, r, "unlink risk item", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemRisks lists the risks a work item reduces
//
//	@Summary		List Work Item Risks
//	@Description	list the risks a work item reduces that the caller can read
//	@Tags			risk
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Risk}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/risks [get]
func (s *Service) handleProjectItemRisks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		risks, err := s.RiskDataSvc.ListItemRisks(r.Context(), ids[0], ids[1], actor(r, "projectId"))
		if err != nil {
			s.failure(w, r, "list item risks", err)
			return
		}

		web.Success(w, http.StatusOK, risks, nil)
	}
}

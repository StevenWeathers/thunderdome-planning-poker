package riskapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// riskPath reads what registers the risk and which risk it is from the route
func riskPath(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.RiskScope, string, bool) {
	owner, ok := scope(w, r, pathName)
	if !ok {
		return owner, "", false
	}
	ids, ok := web.PathIDs(w, r, "riskId")
	if !ok {
		return owner, "", false
	}

	return owner, ids[0], true
}

// handleList lists the risks of a scope
//
//	@Summary		List Risks
//	@Description	list the risks of a scope and of the departments, teams and projects below it that the caller can read, highest score first
//	@Tags			risk
//	@Produce		json
//	@Param			state	query		string	false	"open (the default), closed or all"	Enums(open, closed, all)
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.RiskList}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks [get]
//	@Router			/teams/{teamId}/risks [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks [get]
//	@Router			/projects/{projectId}/risks [get]
func (s *Service) handleList(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		state := r.URL.Query().Get("state")
		switch state {
		case "":
			state = thunderdome.RiskStateOpen
		case thunderdome.RiskStateOpen, thunderdome.RiskStateClosed, thunderdome.RiskStateAll:
		default:
			s.failure(w, r, "list risks", thunderdome.ErrRiskInvalid)
			return
		}

		list, err := s.RiskDataSvc.ListRisks(r.Context(), owner, actor(r, pathName),
			thunderdome.RiskFilter{State: state, Projects: s.projects})
		if err != nil {
			s.failure(w, r, "list risks", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleGet gets one risk
//
//	@Summary		Get Risk
//	@Description	get a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Risk}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId} [get]
//	@Router			/teams/{teamId}/risks/{riskId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId} [get]
//	@Router			/projects/{projectId}/risks/{riskId} [get]
func (s *Service) handleGet(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		risk, err := s.RiskDataSvc.GetRisk(r.Context(), owner, actor(r, pathName), id)
		if err != nil {
			s.failure(w, r, "get risk", err)
			return
		}

		web.Success(w, http.StatusOK, risk, nil)
	}
}

// input reads the risk of the request body
func (s *Service) input(w http.ResponseWriter, r *http.Request) (thunderdome.RiskInput, bool) {
	var input thunderdome.RiskInput
	if !web.DecodeBody(w, r, &input) {
		return input, false
	}
	if err := input.Normalize(); err != nil {
		s.failure(w, r, "read risk", err)
		return input, false
	}

	return input, true
}

// handleCreate registers a risk
//
//	@Summary		Create Risk
//	@Description	register a risk: any non-viewer member of a team or project, only admins of an organization or department
//	@Tags			risk
//	@Produce		json
//	@Param			risk	body		thunderdome.RiskInput	true	"the risk"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Risk}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks [post]
//	@Router			/teams/{teamId}/risks [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks [post]
//	@Router			/projects/{projectId}/risks [post]
func (s *Service) handleCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.input(w, r)
		if !ok {
			return
		}

		risk, err := s.RiskDataSvc.CreateRisk(r.Context(), owner, actor(r, pathName), input)
		if err != nil {
			s.failure(w, r, "create risk", err)
			return
		}

		web.Success(w, http.StatusOK, risk, nil)
	}
}

// handleUpdate saves a risk
//
//	@Summary		Update Risk
//	@Description	replace what is written about a risk, for those who may register there and the risk's owner
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string					true	"the risk ID"
//	@Param			risk	body		thunderdome.RiskInput	true	"the risk"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Risk}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId} [put]
//	@Router			/teams/{teamId}/risks/{riskId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId} [put]
//	@Router			/projects/{projectId}/risks/{riskId} [put]
func (s *Service) handleUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.input(w, r)
		if !ok {
			return
		}

		risk, err := s.RiskDataSvc.UpdateRisk(r.Context(), owner, actor(r, pathName), id, input)
		if err != nil {
			s.failure(w, r, "update risk", err)
			return
		}

		web.Success(w, http.StatusOK, risk, nil)
	}
}

// handleClose closes a risk
//
//	@Summary		Close Risk
//	@Description	close a risk, recording when and by whom, for those who may register there and the risk's owner
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Risk}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/close [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/close [post]
//	@Router			/teams/{teamId}/risks/{riskId}/close [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/close [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/close [post]
//	@Router			/projects/{projectId}/risks/{riskId}/close [post]
func (s *Service) handleClose(pathName string) http.HandlerFunc {
	return s.setClosed(pathName, true)
}

// handleReopen reopens a closed risk
//
//	@Summary		Reopen Risk
//	@Description	reopen a closed risk, for those who may register there
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Risk}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/reopen [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/reopen [post]
//	@Router			/teams/{teamId}/risks/{riskId}/reopen [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/reopen [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/reopen [post]
//	@Router			/projects/{projectId}/risks/{riskId}/reopen [post]
func (s *Service) handleReopen(pathName string) http.HandlerFunc {
	return s.setClosed(pathName, false)
}

func (s *Service) setClosed(pathName string, closed bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		risk, err := s.RiskDataSvc.SetRiskClosed(r.Context(), owner, actor(r, pathName), id, closed)
		if err != nil {
			s.failure(w, r, "close or reopen risk", err)
			return
		}

		web.Success(w, http.StatusOK, risk, nil)
	}
}

// handleDelete deletes a risk
//
//	@Summary		Delete Risk
//	@Description	delete a risk, for admins of the scope and whoever registered it
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId} [delete]
//	@Router			/teams/{teamId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId} [delete]
//	@Router			/projects/{projectId}/risks/{riskId} [delete]
func (s *Service) handleDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		if err := s.RiskDataSvc.DeleteRisk(r.Context(), owner, actor(r, pathName), id); err != nil {
			s.failure(w, r, "delete risk", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleOwners lists who may own a risk
//
//	@Summary		List Risk Owners
//	@Description	list who may own a risk of a scope
//	@Tags			risk
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.RiskOwner}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risk-owners [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risk-owners [get]
//	@Router			/teams/{teamId}/risk-owners [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risk-owners [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risk-owners [get]
//	@Router			/projects/{projectId}/risk-owners [get]
func (s *Service) handleOwners(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, ok := scope(w, r, pathName)
		if !ok {
			return
		}
		owners, err := s.RiskDataSvc.ListRiskOwners(r.Context(), owner)
		if err != nil {
			s.failure(w, r, "list risk owners", err)
			return
		}

		web.Success(w, http.StatusOK, owners, nil)
	}
}

// riskMove is where a risk is moved to
type riskMove struct {
	// Kind is organization, department, team or project
	Kind string `json:"kind" validate:"required,oneof=organization department team project"`
	ID   string `json:"id" validate:"required,uuid"`
} //	@name	riskapi.riskMove

// handleMoveTargets lists where a risk may be moved
//
//	@Summary		List Risk Move Targets
//	@Description	list where in the organization the caller may move a risk
//	@Tags			risk
//	@Produce		json
//	@Param			riskId	path		string	true	"the risk ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.RiskSource}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/move-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/move-targets [get]
//	@Router			/teams/{teamId}/risks/{riskId}/move-targets [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/move-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/move-targets [get]
//	@Router			/projects/{projectId}/risks/{riskId}/move-targets [get]
func (s *Service) handleMoveTargets(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}

		targets, err := s.RiskDataSvc.ListRiskMoveTargets(r.Context(), owner, actor(r, pathName), id, s.projects)
		if err != nil {
			s.failure(w, r, "list risk move targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleMove moves a risk within its organization
//
//	@Summary		Move Risk
//	@Description	move a risk to another organization scope, department, team or project of its organization. An owner who may not own it there is cleared.
//	@Tags			risk
//	@Accept			json
//	@Produce		json
//	@Param			riskId	path		string		true	"the risk ID"
//	@Param			move	body		riskMove	true	"where to move it"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/organizations/{orgId}/risks/{riskId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/risks/{riskId}/move [post]
//	@Router			/teams/{teamId}/risks/{riskId}/move [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/risks/{riskId}/move [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/risks/{riskId}/move [post]
//	@Router			/projects/{projectId}/risks/{riskId}/move [post]
func (s *Service) handleMove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := riskPath(w, r, pathName)
		if !ok {
			return
		}
		var move riskMove
		if !web.DecodeValid(w, r, &move) {
			return
		}

		var target thunderdome.RiskScope
		switch move.Kind {
		case thunderdome.RiskScopeProject:
			if !s.projects {
				s.failure(w, r, "move risk", thunderdome.ErrRiskMoveInvalid)
				return
			}
			target.ProjectID = move.ID
		case thunderdome.RiskScopeTeam:
			target.TeamID = move.ID
		case thunderdome.RiskScopeDepartment:
			target.DepartmentID = move.ID
		default:
			target.OrganizationID = move.ID
		}
		if err := s.RiskDataSvc.MoveRisk(r.Context(), owner, actor(r, pathName), id, target); err != nil {
			s.failure(w, r, "move risk", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

package diagramapi

import (
	"net/http"
	"strconv"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type diagramApprovalRequestBody struct {
	UserIDs []string `json:"userIds" validate:"required,min=1,max=20,dive,uuid"`
} //	@name	http.diagramApprovalRequestBody

type diagramDecisionRequestBody struct {
	Decision string `json:"decision" validate:"required,oneof=approved changes_requested"`
	// Note says why, which asking for changes needs
	Note string `json:"note"`
} //	@name	http.diagramDecisionRequestBody

type diagramApprovalRuleRequestBody struct {
	// Min is how many of those asked must approve, 0 for all of them
	Min int `json:"min" validate:"min=0,max=20"`
} //	@name	http.diagramApprovalRuleRequestBody

// approvalPath reads the diagram and version of a sign off request
func approvalPath(w http.ResponseWriter, r *http.Request, pathName string, more ...string) ([]string, int, bool) {
	ids, ok := web.PathIDs(w, r, append([]string{pathName, "diagramId"}, more...)...)
	if !ok {
		return nil, 0, false
	}
	version, err := strconv.Atoi(r.PathValue("version"))
	if err != nil || version < 1 {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrDiagramApprovalInvalid.Error()))
		return nil, 0, false
	}

	return ids, version, true
}

// handleGetDiagramApproval gets the sign off of a version of a diagram
//
//	@Summary		Get Diagram Version Approval
//	@Description	gets how many must approve a published version, who was asked and what each decided
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			version			path		int		true	"the version number"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.DiagramApproval}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals [get]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/approvals [get]
func (s *Service) handleGetDiagramApproval(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, pathName)
		if !ok {
			return
		}
		approval, err := s.DiagramDataSvc.GetDiagramApproval(r.Context(), ownerScope(pathName, ids[0]), ids[1], version)
		if err != nil {
			s.diagramFailure(w, r, "get diagram approval", err)
			return
		}

		web.Success(w, http.StatusOK, approval, nil)
	}
}

// handleDiagramApprovalRule sets how many must approve a version
//
//	@Summary		Set Diagram Approval Rule
//	@Description	sets how many of those asked must approve a published version, 0 for all of them. Anyone asking for changes holds it back anyway.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string							false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string							false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string							false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string							false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string							true	"the diagram ID"
//	@Param			version			path		int								true	"the version number"
//	@Param			rule			body		diagramApprovalRuleRequestBody	true	"the rule"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/approval-rule [put]
func (s *Service) handleDiagramApprovalRule(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, pathName)
		if !ok {
			return
		}
		var body diagramApprovalRuleRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrDiagramApprovalInvalid.Error()))
			return
		}
		if err := s.DiagramDataSvc.SetDiagramApprovalRule(r.Context(), ownerScope(pathName, ids[0]), ids[1], version, body.Min); err != nil {
			s.diagramFailure(w, r, "set diagram approval rule", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramApprovalRequest asks people to approve a version of a diagram
//
//	@Summary		Request Diagram Approval
//	@Description	asks people who can open the project to approve a published version, and tells them
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			version			path		int							true	"the version number"
//	@Param			approvers		body		diagramApprovalRequestBody	true	"who to ask"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals [post]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/approvals [post]
func (s *Service) handleDiagramApprovalRequest(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, pathName)
		if !ok {
			return
		}
		var body diagramApprovalRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrDiagramApprovalInvalid.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.DiagramDataSvc.RequestDiagramApproval(r.Context(), ownerScope(pathName, ids[0]), ids[1], userID, version,
			body.UserIDs); err != nil {
			s.diagramFailure(w, r, "request diagram approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramDecision records what an approver decided
//
//	@Summary		Decide Diagram Approval
//	@Description	approves a version or asks for changes, for one asked to. Viewers can. It can be changed.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string						false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string						false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string						false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string						false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string						true	"the diagram ID"
//	@Param			version			path		int							true	"the version number"
//	@Param			decision		body		diagramDecisionRequestBody	true	"the decision"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/decision [put]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/decision [put]
func (s *Service) handleDiagramDecision(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, pathName)
		if !ok {
			return
		}
		var body diagramDecisionRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrDiagramApprovalInvalid.Error()))
			return
		}
		if err := s.DiagramDataSvc.DecideDiagramApproval(r.Context(), ownerScope(pathName, ids[0]), ids[1], sessionUserID(r), version,
			body.Decision, body.Note); err != nil {
			s.diagramFailure(w, r, "decide diagram approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDiagramApproverRemove takes back the asking of a person
//
//	@Summary		Remove Diagram Approver
//	@Description	removes a person from those asked to approve a version. Only an admin can remove one who has decided.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's diagrams"
//	@Param			teamId			path		string	false	"the team ID, for a team's diagrams"
//	@Param			departmentId	path		string	false	"the department ID, for a department's diagrams"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's diagrams"
//	@Param			diagramId		path		string	true	"the diagram ID"
//	@Param			version			path		int		true	"the version number"
//	@Param			userId			path		string	true	"the approver's user ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
func (s *Service) handleDiagramApproverRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, pathName, "userId")
		if !ok {
			return
		}
		isAdmin := ownerAdmin(r, pathName)
		if err := s.DiagramDataSvc.RemoveDiagramApprover(r.Context(), ownerScope(pathName, ids[0]), ids[1], version, ids[2],
			isAdmin); err != nil {
			s.diagramFailure(w, r, "remove diagram approver", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

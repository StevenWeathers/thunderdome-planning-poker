package projectapi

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

// approvalPath reads the diagram and version of a sign off request
func approvalPath(w http.ResponseWriter, r *http.Request, more ...string) ([]string, int, bool) {
	ids, ok := web.PathIDs(w, r, append([]string{"projectId", "diagramId"}, more...)...)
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

// handleGetProjectDiagramApprovers gets who was asked to approve a version of a diagram
//
//	@Summary		Get Project Diagram Version Approvers
//	@Description	gets who was asked to approve a published version and what each decided
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			version		path		int		true	"the version number"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.DiagramApprover}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals [get]
func (s *Service) handleGetProjectDiagramApprovers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r)
		if !ok {
			return
		}
		approvers, err := s.DiagramDataSvc.ListDiagramApprovers(r.Context(), ids[0], ids[1], version)
		if err != nil {
			s.diagramFailure(w, r, "list diagram approvers", err)
			return
		}

		web.Success(w, http.StatusOK, approvers, nil)
	}
}

// handleProjectDiagramApprovalRequest asks people to approve a version of a diagram
//
//	@Summary		Request Project Diagram Approval
//	@Description	asks people who can open the project to approve a published version, and tells them
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			version		path		int							true	"the version number"
//	@Param			approvers	body		diagramApprovalRequestBody	true	"who to ask"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals [post]
func (s *Service) handleProjectDiagramApprovalRequest() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r)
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
		if err := s.DiagramDataSvc.RequestDiagramApproval(r.Context(), ids[0], ids[1], userID, version,
			body.UserIDs); err != nil {
			s.diagramFailure(w, r, "request diagram approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectDiagramDecision records what an approver decided
//
//	@Summary		Decide Project Diagram Approval
//	@Description	approves a version or asks for changes, for one asked to. Viewers can. It can be changed.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			diagramId	path		string						true	"the diagram ID"
//	@Param			version		path		int							true	"the version number"
//	@Param			decision	body		diagramDecisionRequestBody	true	"the decision"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/decision [put]
func (s *Service) handleProjectDiagramDecision() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r)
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
		if err := s.DiagramDataSvc.DecideDiagramApproval(r.Context(), ids[0], ids[1], sessionUserID(r), version,
			body.Decision, body.Note); err != nil {
			s.diagramFailure(w, r, "decide diagram approval", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectDiagramApproverRemove takes back the asking of a person
//
//	@Summary		Remove Project Diagram Approver
//	@Description	removes a person from those asked to approve a version. Only an admin can remove one who has decided.
//	@Tags			diagram
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			diagramId	path		string	true	"the diagram ID"
//	@Param			version		path		int		true	"the version number"
//	@Param			userId		path		string	true	"the approver's user ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/diagrams/{diagramId}/versions/{version}/approvals/{userId} [delete]
func (s *Service) handleProjectDiagramApproverRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, version, ok := approvalPath(w, r, "userId")
		if !ok {
			return
		}
		userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
		role, _ := r.Context().Value(web.ContextKeyUserProjectRole).(string)
		isAdmin := userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
		if err := s.DiagramDataSvc.RemoveDiagramApprover(r.Context(), ids[0], ids[1], version, ids[2],
			isAdmin); err != nil {
			s.diagramFailure(w, r, "remove diagram approver", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

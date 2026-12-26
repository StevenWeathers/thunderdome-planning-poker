package sketchboardapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type sketchboardApprovalRequestBody struct {
	UserIDs []string `json:"userIds" validate:"required,min=1,max=20,dive,uuid"`
} //	@name	http.sketchboardApprovalRequestBody

type sketchboardDecisionRequestBody struct {
	Decision string `json:"decision" validate:"required,oneof=approved changes_requested"`
	// Note says why, which asking for changes needs
	Note string `json:"note"`
} //	@name	http.sketchboardDecisionRequestBody

type sketchboardApprovalRuleRequestBody struct {
	// Min is how many of those asked must approve, 0 for all of them
	Min int `json:"min" validate:"min=0,max=20"`
} //	@name	http.sketchboardApprovalRuleRequestBody

// registerApproval adds the sign off of published versions. Viewers may be asked, so they may decide.
func (s *Service) registerApproval(router *http.ServeMux, path string, pathName string, read guard, write guard) {
	version := path + "/{sketchboardId}/versions/{version}"
	router.Handle("GET "+version+"/approvals", read(s.handleApproval(pathName)))
	router.Handle("PUT "+version+"/approval-rule", write(s.handleApprovalRule(pathName)))
	router.Handle("POST "+version+"/approvals", write(s.handleRequestApproval(pathName)))
	router.Handle("DELETE "+version+"/approvals/{userId}", write(s.handleRemoveApprover(pathName)))
	router.Handle("PUT "+version+"/decision", read(s.handleDecision(pathName)))
}

// approvalBody reads and checks the body of a request about a sign off
func (s *Service) approvalBody(w http.ResponseWriter, r *http.Request, body any) bool {
	if !web.DecodeBody(w, r, body) {
		return false
	}
	if err := validate.Struct(body); err != nil {
		s.failure(w, r, "validate sketchboard approval", thunderdome.ErrSketchboardApprovalInvalid)
		return false
	}

	return true
}

// handleApproval gets the sign off of a version
//
//	@Summary		Get Sketchboard Version Sign Off
//	@Description	get who was asked to approve a published version of a sketchboard and what they decided
//	@Tags			sketchboard
//	@Produce		json
//	@Param			teamId			path		string	true	"the team, or department, organization or project ID"
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			version			path		int		true	"the version"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.SketchboardApproval}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/approvals [get]
func (s *Service) handleApproval(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		approval, err := s.SketchboardDataSvc.GetSketchboardApproval(r.Context(), owner, id, version)
		if err != nil {
			s.failure(w, r, "get sketchboard approval", err)
			return
		}
		web.Success(w, http.StatusOK, approval, nil)
	}
}

// handleApprovalRule sets how many must approve a version
//
//	@Summary		Set Sketchboard Version Approval Rule
//	@Description	set how many of those asked must approve a version, 0 for all of them
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string								true	"the team, or department, organization or project ID"
//	@Param			sketchboardId	path		string								true	"the sketchboard ID"
//	@Param			version			path		int									true	"the version"
//	@Param			rule			body		sketchboardApprovalRuleRequestBody	true	"the rule"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/approval-rule [put]
func (s *Service) handleApprovalRule(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardApprovalRuleRequestBody
		if !s.approvalBody(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.SetSketchboardApprovalRule(r.Context(), owner, id, version, body.Min); err != nil {
			s.failure(w, r, "set sketchboard approval rule", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRequestApproval asks people to approve a version
//
//	@Summary		Request Sketchboard Version Sign Off
//	@Description	ask people to approve a published version of a sketchboard
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string							true	"the team, or department, organization or project ID"
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			version			path		int								true	"the version"
//	@Param			approvers		body		sketchboardApprovalRequestBody	true	"who to ask"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/approvals [post]
func (s *Service) handleRequestApproval(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardApprovalRequestBody
		if !s.approvalBody(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.RequestSketchboardApproval(r.Context(), owner, id, userID(r), version,
			body.UserIDs); err != nil {
			s.failure(w, r, "request sketchboard approval", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDecision records what an approver decided
//
//	@Summary		Decide Sketchboard Version Sign Off
//	@Description	approve a version of a sketchboard, or ask for changes to it, as someone asked to
//	@Tags			sketchboard
//	@Accept			json
//	@Produce		json
//	@Param			teamId			path		string							true	"the team, or department, organization or project ID"
//	@Param			sketchboardId	path		string							true	"the sketchboard ID"
//	@Param			version			path		int								true	"the version"
//	@Param			decision		body		sketchboardDecisionRequestBody	true	"the decision"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/decision [put]
func (s *Service) handleDecision(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		var body sketchboardDecisionRequestBody
		if !s.approvalBody(w, r, &body) {
			return
		}
		if err := s.SketchboardDataSvc.DecideSketchboardApproval(r.Context(), owner, id, userID(r), version,
			body.Decision, body.Note); err != nil {
			s.failure(w, r, "decide sketchboard approval", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleRemoveApprover takes back the asking of a person
//
//	@Summary		Remove Sketchboard Version Approver
//	@Description	take back the asking of a person, which only an admin can do once they have decided
//	@Tags			sketchboard
//	@Produce		json
//	@Param			teamId			path		string	true	"the team, or department, organization or project ID"
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			version			path		int		true	"the version"
//	@Param			userId			path		string	true	"the approver"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/versions/{version}/approvals/{userId} [delete]
func (s *Service) handleRemoveApprover(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, version, ok := s.boardVersion(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "userId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.RemoveSketchboardApprover(r.Context(), owner, id, version, ids[0],
			ownerAdmin(r, pathName)); err != nil {
			s.failure(w, r, "remove sketchboard approver", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

package workitems

import (
	"context"
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemProjectMoveRequestBody struct {
	TargetProjectID string                                `json:"targetProjectId" validate:"required,uuid"`
	Types           map[string]thunderdome.ItemMoveChoice `json:"types" validate:"max=50"`
	Statuses        map[string]thunderdome.ItemMoveChoice `json:"statuses" validate:"max=50"`
	Priorities      map[string]thunderdome.ItemMoveChoice `json:"priorities" validate:"max=50"`
} //	@name	http.itemProjectMoveRequestBody

// confirmMoveTarget checks the person may move work items to the target project: they work in it, and the move is
// covered by a subscription when the instance asks for one. It writes the failure response.
func (s *Service) confirmMoveTarget(w http.ResponseWriter, r *http.Request, projectID string, targetID string) bool {
	if err := validate.Var(targetID, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}
	if targetID == projectID {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrItemMoveInvalid.Error()))
		return false
	}

	ctx := r.Context()
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	userType, _ := ctx.Value(web.ContextKeyUserType).(string)
	if userType == thunderdome.AdminUserType {
		return true
	}

	member, role, err := s.ProjectDataSvc.IsUserProjectMember(ctx, userID, targetID)
	if err != nil || !member || role == thunderdome.EntityViewerUserType {
		web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "PROJECT_MEMBERSHIP_REQUIRED"))
		return false
	}

	// either project being subscribed is enough
	for _, id := range []string{projectID, targetID} {
		paid, err := s.Guard.ProjectIsPaid(ctx, id)
		if err != nil {
			s.failures().Project(w, r, "check project subscription", err)
			return false
		}
		if paid {
			return true
		}
	}
	web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED"))

	return false
}

// canManageProjectLookups reports whether the person administers whoever owns the project, which is who may add types,
// statuses and priorities to it
func (s *Service) canManageProjectLookups(ctx context.Context, projectID string) bool {
	userID, _ := ctx.Value(web.ContextKeyUserID).(string)
	if userType, _ := ctx.Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true
	}
	if paid, err := s.Guard.ProjectIsPaid(ctx, projectID); err != nil || !paid {
		return false
	}

	project, err := s.ProjectDataSvc.GetProjectByID(ctx, projectID)
	if err != nil {
		return false
	}
	admin := func(role *string) bool { return role != nil && *role == thunderdome.AdminUserType }

	switch {
	case project.TeamID != nil:
		roles, err := s.TeamDataSvc.TeamUserRolesByUserID(ctx, userID, *project.TeamID)
		return err == nil && (admin(roles.TeamRole) || admin(roles.DepartmentRole) || admin(roles.OrganizationRole))
	case project.DepartmentID != nil && project.OrganizationID != nil:
		orgRole, deptRole, err := s.OrganizationDataSvc.DepartmentUserRole(ctx, userID, *project.OrganizationID,
			*project.DepartmentID)
		return err == nil && (orgRole == thunderdome.AdminUserType || deptRole == thunderdome.AdminUserType)
	case project.OrganizationID != nil:
		role, err := s.OrganizationDataSvc.OrganizationUserRole(ctx, userID, *project.OrganizationID)
		return err == nil && role == thunderdome.AdminUserType
	}

	return false
}

// handleGetProjectItemMovePreview shows what moving a work item to another project takes along
//
//	@Summary		Preview Project Item Move
//	@Description	lists the sub-items that move with a work item, the types, statuses and priorities they use, and what the
//	@Description	target project offers instead. Moving is part of the paid features when subscriptions are enabled: the
//	@Description	source or the target project must be subscribed.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the item ID"
//	@Param			targetProjectId	query		string	true	"the project to move to"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ItemMovePreview}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/move-preview [get]
func (s *Service) handleGetProjectItemMovePreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		targetID := r.URL.Query().Get("targetProjectId")
		if !s.confirmMoveTarget(w, r, ids[0], targetID) {
			return
		}

		preview, err := s.WorkItemDataSvc.PreviewItemMove(r.Context(), ids[0], ids[1], targetID)
		if err != nil {
			s.failures().WorkItem(w, r, "preview item move", err)
			return
		}

		preview.CanCreate = s.canManageProjectLookups(r.Context(), targetID)
		web.Success(w, http.StatusOK, preview, nil)
	}
}

// handleProjectItemMoveToProject moves a work item to another project
//
//	@Summary		Move Project Item To Project
//	@Description	moves a work item and its sub-items to another project. They get the next keys of the target project and
//	@Description	their old keys and links still lead to them. Comments, links, attachments, history and watchers go with
//	@Description	them, the sprint and release are cleared. A type, status or priority the target doesn't offer under the
//	@Description	same key is replaced as the body says, or copied into the target project's owner by those who manage it.
//	@Description	The person moving administers the project and works in the target. Part of the paid features when
//	@Description	subscriptions are enabled: the source or the target project must be subscribed.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			move		body		itemProjectMoveRequestBody	true	"the target project and what the types, statuses and priorities become"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/project [put]
func (s *Service) handleProjectItemMoveToProject() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemProjectMoveRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		body.TargetProjectID = strings.TrimSpace(body.TargetProjectID)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !s.confirmMoveTarget(w, r, ids[0], body.TargetProjectID) {
			return
		}

		ctx := r.Context()
		userID, _ := ctx.Value(web.ContextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.MoveItemToProject(ctx, ids[0], ids[1], userID, body.TargetProjectID,
			thunderdome.ItemMoveMapping{Types: body.Types, Statuses: body.Statuses, Priorities: body.Priorities},
			s.canManageProjectLookups(ctx, body.TargetProjectID),
		)
		if err != nil {
			s.failures().WorkItem(w, r, "move item to project", err)
			return
		}

		// the source project is told by the route, the target is told here
		if s.ProjectLive != nil {
			s.ProjectLive.Publish(body.TargetProjectID, userID, projectlive.Change{Section: "items", ItemID: item.ID})
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleGetItemLocation finds where a work item is now
//
//	@Summary		Get Work Item Location
//	@Description	finds the project holding a work item, which links made before it was moved to another project name
//	@Description	the old one of. Only for items in projects the user can open.
//	@Tags			workItem
//	@Produce		json
//	@Param			itemId	path		string	true	"the item ID"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.ItemLocation}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/work-items/{itemId}/location [get]
func (s *Service) handleGetItemLocation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "itemId")
		if !ok {
			return
		}

		location, err := s.WorkItemDataSvc.GetItemLocation(r.Context(), access.ItemViewer(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get item location", err)
			return
		}

		web.Success(w, http.StatusOK, location, nil)
	}
}

// handleGetProjectItemByKey finds the work item a key leads to
//
//	@Summary		Get Project Item By Key
//	@Description	finds the work item a project's key names, whether it is the item's key now or one it had before it was
//	@Description	moved to another project. Only for items in projects the user can open.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemKey		path		string	true	"the item key, such as PROJ-12"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ItemLocation}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-keys/{itemKey} [get]
func (s *Service) handleGetProjectItemByKey() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		key := strings.TrimSpace(r.PathValue("itemKey"))
		if err := validate.Var(key, "required,max=20"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		location, err := s.WorkItemDataSvc.FindItemByKey(r.Context(), access.ItemViewer(r), ids[0], key)
		if err != nil {
			s.failures().WorkItem(w, r, "find item by key", err)
			return
		}

		web.Success(w, http.StatusOK, location, nil)
	}
}

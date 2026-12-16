package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetItemViews gets the person's saved views of a project's work items
//
//	@Summary		Get Item Views
//	@Description	get the views of the project's work items the user saved, and those the project shares, which are first. Viewers of the
//	@Description	project can save views of their own.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	standardJsonResponse{data=[]thunderdome.ItemView}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-views [get]
func (s *Service) handleGetItemViews() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		views, err := s.WorkItemDataSvc.ListItemViews(r.Context(), ids[0], userID)
		if err != nil {
			s.workItemFailure(w, r, "list item views", err)
			return
		}

		s.Success(w, r, http.StatusOK, views, nil)
	}
}

// handleItemViewCreate saves a view of a project's work items
//
//	@Summary		Create Item View
//	@Description	saves the filters of the work item list under a name. The filters are search, typeId, statusId,
//	@Description	priorityId, assigneeId, reporterId, parentId, label, releaseId, sprintId, archived, flagged and techDebt, and at
//	@Description	least one has to be set. A person has at most 50 views in a project, with names of at most 60 characters,
//	@Description	never the same twice. Set shared to share the view with everyone who can
//	@Description	open the project, which only project admins do, up to 50 of them.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			view		body		thunderdome.ItemViewInput	true	"the name and filters"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemView}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-views [post]
func (s *Service) handleItemViewCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var input thunderdome.ItemViewInput
		if !s.decodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			s.workItemFailure(w, r, "create item view", err)
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		view, err := s.WorkItemDataSvc.CreateItemView(r.Context(), ids[0], userID, s.isProjectAdmin(r), input)
		if err != nil {
			s.workItemFailure(w, r, "create item view", err)
			return
		}

		s.Success(w, r, http.StatusOK, view, nil)
	}
}

// handleItemViewUpdate replaces a saved view
//
//	@Summary		Update Item View
//	@Description	replaces the name, sharing and filters of a view the user saved, or of a shared view when the user is a project
//	@Description	admin. A shared view that stops being shared becomes the admin's own.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			viewId		path		string						true	"the view ID"
//	@Param			view		body		thunderdome.ItemViewInput	true	"the name and filters"
//	@Success		200			{object}	standardJsonResponse{data=thunderdome.ItemView}
//	@Failure		400			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		409			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-views/{viewId} [put]
func (s *Service) handleItemViewUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "viewId")
		if !ok {
			return
		}
		var input thunderdome.ItemViewInput
		if !s.decodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			s.workItemFailure(w, r, "update item view", err)
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		view, err := s.WorkItemDataSvc.UpdateItemView(r.Context(), ids[0], userID, s.isProjectAdmin(r), ids[1], input)
		if err != nil {
			s.workItemFailure(w, r, "update item view", err)
			return
		}

		s.Success(w, r, http.StatusOK, view, nil)
	}
}

// handleItemViewDelete removes a saved view
//
//	@Summary		Delete Item View
//	@Description	removes a view the user saved, or a shared one when the user is a project admin
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			viewId		path		string	true	"the view ID"
//	@Success		200			{object}	standardJsonResponse{}
//	@Failure		404			{object}	standardJsonResponse{}
//	@Failure		500			{object}	standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-views/{viewId} [delete]
func (s *Service) handleItemViewDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := s.pathIDs(w, r, "projectId", "viewId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(contextKeyUserID).(string)
		if err := s.WorkItemDataSvc.DeleteItemView(r.Context(), ids[0], userID, s.isProjectAdmin(r), ids[1]); err != nil {
			s.workItemFailure(w, r, "delete item view", err)
			return
		}

		s.Success(w, r, http.StatusOK, nil, nil)
	}
}

// isProjectAdmin says whether the request was made by an admin of the project or of the app
func (s *Service) isProjectAdmin(r *http.Request) bool {
	ctx := r.Context()
	userType, _ := ctx.Value(contextKeyUserType).(string)
	role, _ := ctx.Value(contextKeyUserProjectRole).(string)

	return userType == thunderdome.AdminUserType || role == thunderdome.AdminUserType
}

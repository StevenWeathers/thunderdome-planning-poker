package workitems

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type itemCloneRequestBody struct {
	// Title names the clone, "Clone of" and the original's title when left out
	Title string `json:"title" validate:"max=255"`
	// TargetProjectID clones into another project, with what its type and priority become there
	TargetProjectID string                                `json:"targetProjectId" validate:"omitempty,uuid"`
	Types           map[string]thunderdome.ItemMoveChoice `json:"types" validate:"max=50"`
	Priorities      map[string]thunderdome.ItemMoveChoice `json:"priorities" validate:"max=50"`
} //	@name	http.itemCloneRequestBody

// handleProjectItemClone makes a copy of a work item
//
//	@Summary		Clone Project Item
//	@Description	makes a new work item from an existing one, in the same project or, when the body names a target, in
//	@Description	another the user works in, which leaves off the parent and needs the source or target subscribed when
//	@Description	subscriptions are enabled. It gets the title, description,
//	@Description	type, priority, story points, labels, assignees and parent of the original. The person cloning is its
//	@Description	reporter, it takes the first status offered and goes to the end of the project's order. Sub-items,
//	@Description	comments, attachments, links, web links, history, sprint, release and dates are not copied.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			clone		body		itemCloneRequestBody	false	"a title for the clone"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/clone [post]
func (s *Service) handleProjectItemClone() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemCloneRequestBody
		// the body is optional
		if r.ContentLength != 0 && !web.DecodeBody(w, r, &body) {
			return
		}
		body.Title = strings.TrimSpace(body.Title)
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if body.TargetProjectID != "" && body.TargetProjectID != ids[0] {
			// cloning across projects is paid as moving is, or it would get round that
			if !s.confirmMoveTarget(w, r, ids[0], body.TargetProjectID) {
				return
			}
			item, err := s.WorkItemDataSvc.CloneItemToProject(r.Context(), ids[0], ids[1], userID, body.Title,
				body.TargetProjectID, thunderdome.ItemMoveMapping{Types: body.Types, Priorities: body.Priorities},
				s.canManageProjectLookups(r.Context(), body.TargetProjectID))
			if err != nil {
				s.failures().WorkItem(w, r, "clone item to project", err)
				return
			}
			if s.ProjectLive != nil {
				s.ProjectLive.Publish(body.TargetProjectID, userID, projectlive.Change{Section: "items", ItemID: item.ID})
			}
			web.Success(w, http.StatusOK, item, nil)
			return
		}
		item, err := s.WorkItemDataSvc.CloneItem(r.Context(), ids[0], ids[1], userID, body.Title)
		if err != nil {
			s.failures().WorkItem(w, r, "clone item", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleGetProjectItemClonePreview shows what cloning a work item into another project takes along
//
//	@Summary		Preview Project Item Clone
//	@Description	lists the type and priority of a work item with what the target project offers instead, and the
//	@Description	assignees and skills a clone there would be without
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the item ID"
//	@Param			targetProjectId	query		string	true	"the project to clone into"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.ItemMovePreview}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		403				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/clone-preview [get]
func (s *Service) handleGetProjectItemClonePreview() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		targetID := r.URL.Query().Get("targetProjectId")
		if !s.confirmMoveTarget(w, r, ids[0], targetID) {
			return
		}
		preview, err := s.WorkItemDataSvc.PreviewItemClone(r.Context(), ids[0], ids[1], targetID)
		if err != nil {
			s.failures().WorkItem(w, r, "preview item clone", err)
			return
		}
		preview.CanCreate = s.canManageProjectLookups(r.Context(), targetID)
		web.Success(w, http.StatusOK, preview, nil)
	}
}

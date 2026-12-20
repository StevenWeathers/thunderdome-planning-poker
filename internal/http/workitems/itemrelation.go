package workitems

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

type itemRelationRequestBody struct {
	// Relation is how this item relates to the other
	Relation string `json:"relation" validate:"required,oneof=blocks blockedBy duplicates duplicatedBy relatesTo satisfies satisfiedBy verifies verifiedBy derivedFrom parentOf"`
	// ItemID is the other item, which may be in another project the user can open
	ItemID string `json:"itemId" validate:"required,uuid"`
} //	@name	http.itemRelationRequestBody

// handleGetProjectItemLinks gets a work item's links to other items
//
//	@Summary		Get Project Item Links
//	@Description	get a work item's links. Items in projects the user can't open are marked restricted and give only
//	@Description	their key.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemRelation}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/links [get]
func (s *Service) handleGetProjectItemLinks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		links, err := s.WorkItemDataSvc.ListItemRelations(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			s.failures().WorkItem(w, r, "list item links", err)
			return
		}

		web.Success(w, http.StatusOK, links, nil)
	}
}

// handleProjectItemLinkCreate links a work item to another
//
//	@Summary		Create Project Item Link
//	@Description	links a work item to another in any project the user can open. Two items have at most one link.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			link		body		itemRelationRequestBody	true	"the relation and the other item"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/links [post]
func (s *Service) handleProjectItemLinkCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body itemRelationRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		err := s.WorkItemDataSvc.AddItemRelation(r.Context(), ids[0], ids[1], access.ItemViewer(r), body.Relation, body.ItemID)
		if err != nil {
			s.failures().WorkItem(w, r, "link items", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemLinkDelete removes a work item's link
//
//	@Summary		Delete Project Item Link
//	@Description	removes one of a work item's links
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			linkId		path		string	true	"the link ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/links/{linkId} [delete]
func (s *Service) handleProjectItemLinkDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "linkId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.RemoveItemRelation(r.Context(), ids[0], ids[1], access.ItemViewer(r), ids[2]); err != nil {
			s.failures().WorkItem(w, r, "remove item link", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetProjectItemLinkCandidates searches for items a work item could be linked to
//
//	@Summary		Search Project Item Link Candidates
//	@Description	search the active items of every project the user can open, by key, title or external reference, for ones not linked to
//	@Description	this item yet. Items of its own project come first, at most 20 are returned.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			search		query		string	false	"part of a key, title or external reference"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.LinkedItem}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/link-candidates [get]
func (s *Service) handleGetProjectItemLinkCandidates() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		search := strings.TrimSpace(r.URL.Query().Get("search"))

		items, err := s.WorkItemDataSvc.SearchItemRelationCandidates(r.Context(), ids[0], ids[1], access.ItemViewer(r), search)
		if err != nil {
			s.failures().WorkItem(w, r, "search items to link", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleGetProjectBlockedItems gets which of a project's work items are blocked
//
//	@Summary		Get Project Blocked Items
//	@Description	get the IDs of the project's unfinished work items that are blocked by an unfinished item
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]string}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/blocked-items [get]
func (s *Service) handleGetProjectBlockedItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		blocked, err := s.WorkItemDataSvc.ListBlockedItems(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list blocked items", err)
			return
		}

		web.Success(w, http.StatusOK, blocked, nil)
	}
}

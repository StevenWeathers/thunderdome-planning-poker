package sketchboardapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

// registerItems adds the sketchboards of a project's work items
func (s *Service) registerItems(router *http.ServeMux, path string, read guard, write guard) {
	boards := path + "/items/{itemId}/sketchboards"
	router.Handle("GET "+boards, read(s.handleItemSketchboards()))
	router.Handle("PUT "+boards+"/{sketchboardId}", write(s.handleAttach()))
	router.Handle("DELETE "+boards+"/{sketchboardId}", write(s.handleDetach()))
}

// handleItemSketchboards lists a work item's sketchboards
//
//	@Summary		Get Work Item Sketchboards
//	@Description	get the project's sketchboards attached to a work item, or with an element linking to it
//	@Tags			sketchboard
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the work item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ItemSketchboard}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/sketchboards [get]
func (s *Service) handleItemSketchboards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		boards, err := s.SketchboardDataSvc.ListItemSketchboards(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failure(w, r, "list item sketchboards", err)
			return
		}
		web.Success(w, http.StatusOK, boards, nil)
	}
}

// handleAttach puts a sketchboard on a work item
//
//	@Summary		Attach Sketchboard to Work Item
//	@Description	attach a sketchboard of the project to a work item of it
//	@Tags			sketchboard
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the work item ID"
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/sketchboards/{sketchboardId} [put]
func (s *Service) handleAttach() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "sketchboardId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.AttachSketchboard(r.Context(), ids[0], ids[1], ids[2], userID(r)); err != nil {
			s.failure(w, r, "attach sketchboard", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleDetach takes a sketchboard off a work item
//
//	@Summary		Detach Sketchboard from Work Item
//	@Description	take a sketchboard off a work item, leaving any element linking to the item
//	@Tags			sketchboard
//	@Produce		json
//	@Param			projectId		path		string	true	"the project ID"
//	@Param			itemId			path		string	true	"the work item ID"
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/sketchboards/{sketchboardId} [delete]
func (s *Service) handleDetach() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "sketchboardId")
		if !ok {
			return
		}
		if err := s.SketchboardDataSvc.DetachSketchboard(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			s.failure(w, r, "detach sketchboard", err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

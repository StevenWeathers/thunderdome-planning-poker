package projectapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// The roadmap handlers serve every owner of roadmaps: a project, a team, a department or an organization. Each is made
// with the name of the path value holding the owner's ID.

// roadmapLiveSection is the part of a project that a roadmap change is announced as
const roadmapLiveSection = "roadmaps"

// roadmapCandidateTextMaxLength is the longest text to find roadmap candidates by
const roadmapCandidateTextMaxLength = 100

type roadmapRequestBody struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
} //	@name	http.roadmapRequestBody

type roadmapItemRequestBody struct {
	// ItemID is the work item to put on the roadmap, or ReleaseID the release, one of them
	ItemID    string `json:"itemId" validate:"omitempty,uuid"`
	ReleaseID string `json:"releaseId" validate:"omitempty,uuid"`
} //	@name	http.roadmapItemRequestBody

// roadmapScope reads the owner of the roadmaps from the route
func (s *Service) roadmapScope(w http.ResponseWriter, r *http.Request, pathName string) (thunderdome.RoadmapScope, bool) {
	var scope thunderdome.RoadmapScope
	ids, ok := web.PathIDs(w, r, pathName)
	if !ok {
		return scope, false
	}

	switch pathName {
	case "projectId":
		scope.ProjectID = ids[0]
	case "teamId":
		scope.TeamID = ids[0]
	case "departmentId":
		scope.DepartmentID = ids[0]
	default:
		scope.OrganizationID = ids[0]
	}

	return scope, true
}

// roadmapInput reads and validates the roadmap in the request body
func (s *Service) roadmapInput(w http.ResponseWriter, r *http.Request) (thunderdome.RoadmapInput, bool) {
	var input thunderdome.RoadmapInput
	var body roadmapRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.RoadmapInput{Name: body.Name, Description: body.Description}
	if err := input.Normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate roadmap", err)
		return input, false
	}

	return input, true
}

// handleGetRoadmaps gets the roadmaps of a project, team, department or organization
//
//	@Summary		Get Roadmaps
//	@Description	get the roadmaps of a project, team, department or organization by name
//	@Tags			roadmap
//	@Produce		json
//	@Param			projectId		path		string	false	"the project ID, for a project's roadmaps"
//	@Param			teamId			path		string	false	"the team ID, for a team's roadmaps"
//	@Param			departmentId	path		string	false	"the department ID, for a department's roadmaps"
//	@Param			orgId			path		string	false	"the organization ID, for an organization's roadmaps"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.Roadmap}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps [get]
//	@Router			/teams/{teamId}/roadmaps [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps [get]
//	@Router			/organizations/{orgId}/roadmaps [get]
func (s *Service) handleGetRoadmaps(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}

		roadmaps, err := s.RoadmapDataSvc.ListRoadmaps(r.Context(), scope)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmaps", err)
			return
		}

		web.Success(w, http.StatusOK, roadmaps, nil)
	}
}

// handleGetRoadmap gets one roadmap
//
//	@Summary		Get Roadmap
//	@Description	get a roadmap with how many items are on it
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Roadmap}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId} [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId} [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId} [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId} [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId} [get]
func (s *Service) handleGetRoadmap(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		roadmap, err := s.RoadmapDataSvc.GetRoadmap(r.Context(), scope, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get roadmap", err)
			return
		}

		web.Success(w, http.StatusOK, roadmap, nil)
	}
}

// handleRoadmapCreate creates a roadmap
//
//	@Summary		Create Roadmap
//	@Description	creates a roadmap for a project, team, department or organization, for its admins
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmap	body		roadmapRequestBody	true	"the roadmap"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.Roadmap}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps [post]
//	@Router			/teams/{teamId}/roadmaps [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps [post]
//	@Router			/organizations/{orgId}/roadmaps [post]
func (s *Service) handleRoadmapCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		input, ok := s.roadmapInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		roadmap, err := s.RoadmapDataSvc.CreateRoadmap(r.Context(), scope, userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create roadmap", err)
			return
		}

		s.recordRoadmapEvent(r, roadmap.ID, thunderdome.RoadmapEventCreated, roadmap.Name)
		web.Success(w, http.StatusOK, roadmap, nil)
	}
}

// handleRoadmapUpdate updates a roadmap
//
//	@Summary		Update Roadmap
//	@Description	replaces a roadmap's name and description, for admins
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string				true	"the roadmap ID"
//	@Param			roadmap		body		roadmapRequestBody	true	"the roadmap"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Roadmap}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId} [put]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId} [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId} [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId} [put]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId} [put]
func (s *Service) handleRoadmapUpdate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		input, ok := s.roadmapInput(w, r)
		if !ok {
			return
		}

		roadmap, err := s.RoadmapDataSvc.UpdateRoadmap(r.Context(), scope, ids[0], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update roadmap", err)
			return
		}

		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventUpdated, roadmap.Name)
		web.Success(w, http.StatusOK, roadmap, nil)
	}
}

// handleRoadmapDelete deletes a roadmap
//
//	@Summary		Delete Roadmap
//	@Description	deletes a roadmap and what is on it, the work items and releases stay. For admins.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId} [delete]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId} [delete]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId} [delete]
func (s *Service) handleRoadmapDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		if err := s.RoadmapDataSvc.DeleteRoadmap(r.Context(), scope, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete roadmap", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetRoadmapItems gets what is on a roadmap
//
//	@Summary		Get Roadmap Items
//	@Description	get the work items and releases on a roadmap in order. Those of a project the viewer can't open are given as key, title, dates and status category only, with restricted set.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RoadmapItem}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/items [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/items [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/items [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/items [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/items [get]
func (s *Service) handleGetRoadmapItems(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		items, err := s.RoadmapDataSvc.ListRoadmapItems(r.Context(), scope, ids[0], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmap items", err)
			return
		}

		web.Success(w, http.StatusOK, items, nil)
	}
}

// handleRoadmapItemAdd puts a work item or release on a roadmap
//
//	@Summary		Add Roadmap Item
//	@Description	puts a work item or a release on a roadmap, for admins who can open its project. It must be of a project the roadmap's owner has.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string					true	"the roadmap ID"
//	@Param			item		body		roadmapItemRequestBody	true	"the work item or release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.RoadmapItem}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/items [post]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/items [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/items [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/items [post]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/items [post]
func (s *Service) handleRoadmapItemAdd(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		var body roadmapItemRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		item, err := s.RoadmapDataSvc.AddRoadmapItem(r.Context(), scope, ids[0], userID, access.ItemViewer(r),
			thunderdome.RoadmapItemInput{ItemID: body.ItemID, ReleaseID: body.ReleaseID})
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "add roadmap item", err)
			return
		}

		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventItemAdded, roadmapItemName(item))
		web.Success(w, http.StatusOK, item, nil)
	}
}

// handleRoadmapItemRemove takes a work item or release off a roadmap
//
//	@Summary		Remove Roadmap Item
//	@Description	takes a work item or release off a roadmap, it stays in its project. For admins.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId		path		string	true	"the roadmap ID"
//	@Param			roadmapItemId	path		string	true	"the roadmap item ID, as listed with the roadmap's items"
//	@Success		200				{object}	http.standardJsonResponse{}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Failure		500				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/items/{roadmapItemId} [delete]
func (s *Service) handleRoadmapItemRemove(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId", "roadmapItemId")
		if !ok {
			return
		}

		// what it was is noted, so it is looked up before it goes
		var name string
		if items, err := s.RoadmapDataSvc.ListRoadmapItems(r.Context(), scope, ids[0], access.ItemViewer(r)); err == nil {
			for _, item := range items {
				if item.ID == ids[1] {
					name = roadmapItemName(item)
				}
			}
		}

		if err := s.RoadmapDataSvc.RemoveRoadmapItem(r.Context(), scope, ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "remove roadmap item", err)
			return
		}
		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventItemRemoved, name)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetRoadmapCandidates gets the work items and releases that could go on a roadmap
//
//	@Summary		Get Roadmap Candidates
//	@Description	get the work items and releases that could go on a roadmap: of the owner's projects the person can open, not on it already, with the text in their key, title or name. Releases come first, and each kind is limited to 20.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Param			q			query		string	false	"text to find in the key, title or name"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RoadmapItem}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/candidates [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/candidates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/candidates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/candidates [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/candidates [get]
func (s *Service) handleGetRoadmapCandidates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		text := strings.TrimSpace(r.URL.Query().Get("q"))
		if utf8.RuneCountInString(text) > roadmapCandidateTextMaxLength {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, thunderdome.ErrRoadmapInvalid.Error()))
			return
		}

		candidates, err := s.RoadmapDataSvc.ListRoadmapCandidates(r.Context(), scope, ids[0], access.ItemViewer(r), text,
			thunderdome.RoadmapCandidatesLimit)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmap candidates", err)
			return
		}

		web.Success(w, http.StatusOK, candidates, nil)
	}
}

type roadmapUpdateRequestBody struct {
	Health string `json:"health" validate:"required"`
	Body   string `json:"body"`
	// RiskIDs are the open risks behind an At risk update
	RiskIDs []string `json:"riskIds"`
} //	@name	http.roadmapUpdateRequestBody

// handleGetRoadmapUpdates gets the status updates of a roadmap
//
//	@Summary		Get Roadmap Updates
//	@Description	get the latest status updates of a roadmap, newest first. The newest says how the roadmap is going.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RoadmapUpdate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/updates [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/updates [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/updates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/updates [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/updates [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/updates [get]
func (s *Service) handleGetRoadmapUpdates(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		updates, err := s.RoadmapDataSvc.ListRoadmapUpdates(r.Context(), scope, ids[0], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmap updates", err)
			return
		}

		web.Success(w, http.StatusOK, updates, nil)
	}
}

// notifyRoadmapUpdate tells those who follow a roadmap, and with admins those who administer its owner, that a status
// update was posted. A failure is only logged, as the update has been posted either way.
func (s *Service) notifyRoadmapUpdate(ctx context.Context, roadmapID string, actorID string, health string, admins bool) {
	if err := s.NotificationDataSvc.NotifyRoadmapUpdate(ctx, roadmapID, actorID, health, admins); err != nil {
		s.Logger.Ctx(ctx).Error("notifyRoadmapUpdate error", zap.Error(err), zap.String("roadmap_id", roadmapID))
	}
}

// roadmapItemName is how an item is named in the history: its key, else its title
func roadmapItemName(item *thunderdome.RoadmapItem) string {
	if item.ItemKey != "" {
		return item.ItemKey + " " + item.Title
	}

	return item.Title
}

// recordRoadmapEvent notes a change for the history, which is no reason to fail the change
func (s *Service) recordRoadmapEvent(r *http.Request, roadmapID string, kind string, subject string) {
	userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
	if err := s.RoadmapDataSvc.RecordRoadmapEvent(r.Context(), roadmapID, userID, kind, subject); err != nil {
		s.Logger.Ctx(r.Context()).Error("record roadmap event failed", zap.Error(err), zap.String("roadmap_id", roadmapID))
	}
}

type roadmapWatchResponse struct {
	Watching bool `json:"watching"`
} //	@name	http.roadmapWatchResponse

// handleGetRoadmapWatch gets whether the session user follows the status updates of a roadmap
//
//	@Summary		Get Roadmap Watch
//	@Description	get whether the session user follows the status updates of a roadmap
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=roadmapWatchResponse}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/watch [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/watch [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/watch [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/watch [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/watch [get]
func (s *Service) handleGetRoadmapWatch(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		watching, err := s.RoadmapDataSvc.IsRoadmapWatched(r.Context(), scope, ids[0], userID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get roadmap watch", err)
			return
		}

		web.Success(w, http.StatusOK, roadmapWatchResponse{Watching: watching}, nil)
	}
}

// handleRoadmapWatch starts or stops the session user following the status updates of a roadmap
//
//	@Summary		Watch Roadmap
//	@Description	starts the session user following the status updates of a roadmap, to be notified of each one. DELETE stops.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/watch [delete]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/watch [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/watch [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/watch [delete]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/watch [put]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/watch [delete]
func (s *Service) handleRoadmapWatch(pathName string, watching bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.RoadmapDataSvc.SetRoadmapWatch(r.Context(), scope, ids[0], userID, watching); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set roadmap watch", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetRoadmapEvents gets the history of a roadmap
//
//	@Summary		Get Roadmap History
//	@Description	get the latest 50 things done to a roadmap, newest first: who, what and when
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RoadmapEvent}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/events [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/events [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/events [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/events [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/events [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/events [get]
func (s *Service) handleGetRoadmapEvents(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		events, err := s.RoadmapDataSvc.ListRoadmapEvents(r.Context(), scope, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmap events", err)
			return
		}

		web.Success(w, http.StatusOK, events, nil)
	}
}

// handleRoadmapUpdatePost posts a status update on a roadmap
//
//	@Summary		Post Roadmap Update
//	@Description	posts how a roadmap is going: on_track, at_risk, off_track, completed, on_hold or cancelled, with a note. For admins.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string						true	"the roadmap ID"
//	@Param			update		body		roadmapUpdateRequestBody	true	"the status update"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.RoadmapUpdate}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/updates [post]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/updates [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/updates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/updates [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/updates [post]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/updates [post]
func (s *Service) handleRoadmapUpdatePost(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		var body roadmapUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		input := thunderdome.RoadmapUpdateInput{Health: strings.TrimSpace(body.Health), Body: body.Body, RiskIDs: body.RiskIDs}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate roadmap update", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		// the health before, to tell the admins only when it changes
		before := ""
		if updates, err := s.RoadmapDataSvc.ListRoadmapUpdates(r.Context(), scope, ids[0], access.ItemViewer(r)); err == nil && len(updates) > 0 {
			before = updates[0].Health
		}

		update, err := s.RoadmapDataSvc.CreateRoadmapUpdate(r.Context(), scope, ids[0], access.ItemViewer(r), input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "post roadmap update", err)
			return
		}

		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventHealthUpdated, update.Health)
		// those who follow the roadmap are told of every update, the admins when the health changed. A first update saying
		// all is well is no news to them.
		changed := input.Health != before && (before != "" || input.Health != thunderdome.RoadmapHealthOnTrack)
		s.notifyRoadmapUpdate(r.Context(), ids[0], userID, input.Health, changed)
		web.Success(w, http.StatusOK, update, nil)
	}
}

type roadmapShareResponse struct {
	// Token is empty when the roadmap isn't shared. The link is the app's /shared/roadmaps/{token} page.
	Token string `json:"token"`
	// Locked is set while an admin has locked public sharing, when a link isn't served and none can be made
	Locked bool `json:"locked"`
	// LockReason is why it was locked
	LockReason string `json:"lockReason"`
} //	@name	http.roadmapShareResponse

// handleGetRoadmapShare gets the token of a roadmap's share link
//
//	@Summary		Get Roadmap Share
//	@Description	gets the token of a roadmap's share link, empty when it isn't shared. For admins.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=roadmapShareResponse}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/share [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/share [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/share [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/share [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/share [get]
func (s *Service) handleGetRoadmapShare(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		token, lock, err := s.RoadmapDataSvc.GetRoadmapShare(r.Context(), scope, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get roadmap share", err)
			return
		}

		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventShared, "")
		response := roadmapShareResponse{Token: token}
		if lock != nil {
			response.Locked, response.LockReason = true, lock.Reason
		}
		web.Success(w, http.StatusOK, response, nil)
	}
}

// handleRoadmapShareCreate gives a roadmap a share link
//
//	@Summary		Share Roadmap
//	@Description	gives a roadmap a share link that anyone who has it can read, without signing in, as keys, titles, dates and status only. A new link replaces the old one. For admins. Refused with PUBLIC_LINK_LOCKED while an admin has locked public sharing of it.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=roadmapShareResponse}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/share [post]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/share [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/share [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/share [post]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/share [post]
func (s *Service) handleRoadmapShareCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		token, err := s.RoadmapDataSvc.CreateRoadmapShare(r.Context(), scope, ids[0])
		if errors.Is(err, thunderdome.ErrPublicLinkLocked) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, err.Error()))
			return
		}
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "share roadmap", err)
			return
		}

		web.Success(w, http.StatusOK, roadmapShareResponse{Token: token}, nil)
	}
}

// handleRoadmapShareDelete stops sharing a roadmap
//
//	@Summary		Stop Sharing Roadmap
//	@Description	stops sharing a roadmap, so its link no longer works. For admins.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/share [delete]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/share [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/share [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/share [delete]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/share [delete]
func (s *Service) handleRoadmapShareDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}

		if err := s.RoadmapDataSvc.DeleteRoadmapShare(r.Context(), scope, ids[0]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "stop sharing roadmap", err)
			return
		}
		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventUnshared, "")

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetSharedRoadmap gets a shared roadmap by its token
//
//	@Summary		Get Shared Roadmap
//	@Description	gets a roadmap by the token of its share link, for anyone who has it. Items are given as key, title, dates and status only.
//	@Tags			roadmap
//	@Produce		json
//	@Param			token	path		string	true	"the share token"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.SharedRoadmap}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/roadmaps/{token} [get]
func (s *Service) handleGetSharedRoadmap() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared, err := s.RoadmapDataSvc.GetSharedRoadmap(r.Context(), r.PathValue("token"))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get shared roadmap", err)
			return
		}

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, shared, nil)
	}
}

// handleGetRoadmapViews gets the views the person saved of a roadmap
//
//	@Summary		Get Roadmap Views
//	@Description	gets the views the person saved of a roadmap, by name: its filters, grouping and layout. Only they see them.
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.RoadmapSavedView}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/views [get]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/views [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/views [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/views [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/views [get]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/views [get]
func (s *Service) handleGetRoadmapViews(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		views, err := s.RoadmapDataSvc.ListRoadmapViews(r.Context(), scope, ids[0], userID)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list roadmap views", err)
			return
		}

		web.Success(w, http.StatusOK, views, nil)
	}
}

// handleRoadmapViewCreate saves a view of a roadmap for the person
//
//	@Summary		Save Roadmap View
//	@Description	saves a named view of a roadmap for the person: the filters, grouping and layout set in it
//	@Tags			roadmap
//	@Accept			json
//	@Produce		json
//	@Param			roadmapId	path		string								true	"the roadmap ID"
//	@Param			view		body		thunderdome.RoadmapSavedViewInput	true	"the name and settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.RoadmapSavedView}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/views [post]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/views [post]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/views [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/views [post]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/views [post]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/views [post]
func (s *Service) handleRoadmapViewCreate(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		var input thunderdome.RoadmapSavedViewInput
		if !web.DecodeBody(w, r, &input) {
			return
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save roadmap view", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		view, err := s.RoadmapDataSvc.CreateRoadmapView(r.Context(), scope, ids[0], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save roadmap view", err)
			return
		}

		web.Success(w, http.StatusOK, view, nil)
	}
}

// handleRoadmapViewDelete removes a view the person saved of a roadmap
//
//	@Summary		Delete Roadmap View
//	@Description	removes a view the person saved of a roadmap
//	@Tags			roadmap
//	@Produce		json
//	@Param			roadmapId	path		string	true	"the roadmap ID"
//	@Param			viewId		path		string	true	"the view ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/views/{viewId} [delete]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/views/{viewId} [delete]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/views/{viewId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/views/{viewId} [delete]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/views/{viewId} [delete]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/views/{viewId} [delete]
func (s *Service) handleRoadmapViewDelete(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId", "viewId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.RoadmapDataSvc.DeleteRoadmapView(r.Context(), scope, ids[0], userID, ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete roadmap view", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

type roadmapOrderRequestBody struct {
	// IDs are the roadmap item IDs, all of them once each, in the order to give them
	IDs []string `json:"ids" validate:"required,max=500,dive,uuid"`
} //	@name	http.roadmapOrderRequestBody

// handleRoadmapItemsReorder puts what is on a roadmap in a new order
//
//	@Summary		Reorder Roadmap Items
//	@Description	puts what is on a roadmap in the order given, which must hold the roadmap item ID of each of them once. For admins.
//	@Tags			roadmap
//	@Accept			json
//	@Produce		json
//	@Param			roadmapId	path		string					true	"the roadmap ID"
//	@Param			order		body		roadmapOrderRequestBody	true	"the roadmap item IDs in order"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/roadmaps/{roadmapId}/items/order [put]
//	@Router			/teams/{teamId}/roadmaps/{roadmapId}/items/order [put]
//	@Router			/organizations/{orgId}/teams/{teamId}/roadmaps/{roadmapId}/items/order [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/roadmaps/{roadmapId}/items/order [put]
//	@Router			/organizations/{orgId}/departments/{departmentId}/roadmaps/{roadmapId}/items/order [put]
//	@Router			/organizations/{orgId}/roadmaps/{roadmapId}/items/order [put]
func (s *Service) handleRoadmapItemsReorder(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scope, ok := s.roadmapScope(w, r, pathName)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "roadmapId")
		if !ok {
			return
		}
		var body roadmapOrderRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.RoadmapDataSvc.ReorderRoadmapItems(r.Context(), scope, ids[0], body.IDs); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "reorder roadmap items", err)
			return
		}
		s.recordRoadmapEvent(r, ids[0], thunderdome.RoadmapEventReordered, "")

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// announceRoadmapChange tells those looking at the projects whose work is on a roadmap that it changed, when a
// request worked. The projects are those it had and has, so that what was taken off it is told as well.
func (s *Service) announceRoadmapChange(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		roadmapID := r.PathValue("roadmapId")
		if s.Live == nil || validate.Var(roadmapID, "required,uuid") != nil {
			h(w, r)
			return
		}

		ctx := r.Context()
		projects := make(map[string]struct{})
		collect := func() {
			ids, err := s.RoadmapDataSvc.ListRoadmapProjectIDs(ctx, roadmapID)
			if err != nil {
				s.Logger.Ctx(ctx).Warn("list roadmap projects to announce error", zap.Error(err))
				return
			}
			for _, id := range ids {
				projects[id] = struct{}{}
			}
		}

		collect()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		h(recorder, r)
		if recorder.status >= http.StatusMultipleChoices {
			return
		}
		collect()

		actorID, _ := ctx.Value(web.ContextKeyUserID).(string)
		for id := range projects {
			s.Live.Publish(id, actorID, projectlive.Change{Section: roadmapLiveSection})
		}
	}
}

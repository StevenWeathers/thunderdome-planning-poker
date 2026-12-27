package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type releaseRequestBody struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description"`
	// StartDate and TargetDate are YYYY-MM-DD
	StartDate  string `json:"startDate"`
	TargetDate string `json:"targetDate"`
} //	@name	http.releaseRequestBody

type releaseShipRequestBody struct {
	// Unfinished is what happens to the items that aren't done
	Unfinished string `json:"unfinished" validate:"required,oneof=move remove keep"`
	// TargetReleaseID is the upcoming release unfinished items move to
	TargetReleaseID string `json:"targetReleaseId" validate:"required_if=Unfinished move,omitempty,uuid"`
	// PublishReleaseNotes publishes the release's notes with it, so that the emails about what shipped link them
	PublishReleaseNotes bool `json:"publishReleaseNotes"`
} //	@name	http.releaseShipRequestBody

type itemReleaseRequestBody struct {
	ItemIDs []string `json:"itemIds" validate:"required,min=1,max=1000,dive,uuid"`
	// ReleaseID is the release to put the items in, empty to take them out of theirs
	ReleaseID string `json:"releaseId" validate:"omitempty,uuid"`
	// IncludeChildren moves the items under each too, other than any in a release of their own
	IncludeChildren bool `json:"includeChildren"`
} //	@name	http.itemReleaseRequestBody

// releaseInput reads and validates the release in the request body
func (s *Service) releaseInput(w http.ResponseWriter, r *http.Request) (thunderdome.ReleaseInput, bool) {
	var input thunderdome.ReleaseInput
	var body releaseRequestBody
	if !web.DecodeBody(w, r, &body) {
		return input, false
	}
	if err := validate.Struct(body); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return input, false
	}

	input = thunderdome.ReleaseInput{
		Name: body.Name, Description: body.Description, StartDate: body.StartDate, TargetDate: body.TargetDate,
	}
	if err := input.Normalize(); err != nil {
		failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate release", err)
		return input, false
	}

	return input, true
}

// handleGetProjectReleases gets a project's releases
//
//	@Summary		Get Project Releases
//	@Description	get a project's releases with their progress, those upcoming first
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.Release}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases [get]
func (s *Service) handleGetProjectReleases() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		releases, err := s.WorkItemDataSvc.ListReleases(r.Context(), ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list releases", err)
			return
		}

		web.Success(w, http.StatusOK, releases, nil)
	}
}

// handleGetProjectRelease gets one of a project's releases
//
//	@Summary		Get Project Release
//	@Description	get a release with its progress
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Release}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId} [get]
func (s *Service) handleGetProjectRelease() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}

		release, err := s.WorkItemDataSvc.GetRelease(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get release", err)
			return
		}

		web.Success(w, http.StatusOK, release, nil)
	}
}

// handleProjectReleaseCreate creates a release
//
//	@Summary		Create Project Release
//	@Description	creates an upcoming release, for project admins
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			release		body		releaseRequestBody	true	"the release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Release}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases [post]
func (s *Service) handleProjectReleaseCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.releaseInput(w, r)
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		release, err := s.WorkItemDataSvc.CreateRelease(r.Context(), ids[0], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create release", err)
			return
		}

		web.Success(w, http.StatusOK, release, nil)
	}
}

// handleProjectReleaseUpdate updates a release
//
//	@Summary		Update Project Release
//	@Description	replaces a release's name, description and dates, for project admins
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			releaseId	path		string				true	"the release ID"
//	@Param			release		body		releaseRequestBody	true	"the release"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Release}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId} [put]
func (s *Service) handleProjectReleaseUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		input, ok := s.releaseInput(w, r)
		if !ok {
			return
		}

		release, err := s.WorkItemDataSvc.UpdateRelease(r.Context(), ids[0], ids[1], input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update release", err)
			return
		}

		web.Success(w, http.StatusOK, release, nil)
	}
}

// handleProjectReleaseDelete deletes a release
//
//	@Summary		Delete Project Release
//	@Description	deletes a release, its work items stay and are in no release. For project admins.
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId} [delete]
func (s *Service) handleProjectReleaseDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if err := s.WorkItemDataSvc.DeleteRelease(r.Context(), ids[0], ids[1], userID); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete release", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectReleaseShip marks a release released
//
//	@Summary		Release Project Release
//	@Description	marks a release released, moving its unfinished work items to another upcoming release, taking them
//	@Description	out, or keeping them. For project admins. With publishReleaseNotes the release notes are published
//	@Description	too, which is refused, leaving the release upcoming, for the reasons publishing them is.
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			releaseId	path		string					true	"the release ID"
//	@Param			release		body		releaseShipRequestBody	true	"what happens to unfinished items"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/release [post]
func (s *Service) handleProjectReleaseShip() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		var body releaseShipRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		if body.PublishReleaseNotes && !s.confirmCanPublish(w, r, ids[0]) {
			return
		}

		err := s.WorkItemDataSvc.ShipRelease(r.Context(), ids[0], ids[1], userID, body.Unfinished,
			body.TargetReleaseID, body.PublishReleaseNotes)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "release", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectReleaseReopen makes a release upcoming again
//
//	@Summary		Reopen Project Release
//	@Description	makes a released release upcoming again, for project admins
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/reopen [post]
func (s *Service) handleProjectReleaseReopen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.ReopenRelease(r.Context(), ids[0], ids[1]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "reopen release", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleProjectItemRelease puts work items into a release or takes them out
//
//	@Summary		Set Project Item Release
//	@Description	puts work items into an upcoming release, or takes them out of theirs. Only project admins may
//	@Description	take items out of a released release.
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			items		body		itemReleaseRequestBody	true	"the items and the release"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/item-release [put]
func (s *Service) handleProjectItemRelease() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var body itemReleaseRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		err := s.WorkItemDataSvc.SetItemsRelease(r.Context(), ids[0], userID, body.ItemIDs, body.ReleaseID,
			body.IncludeChildren, access.ContextIsProjectAdmin(r.Context()))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "set item release", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

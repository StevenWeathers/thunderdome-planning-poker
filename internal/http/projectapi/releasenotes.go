package projectapi

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type releaseNotesRequestBody struct {
	Title string `json:"title" validate:"required"`
	// Body is HTML
	Body string `json:"body"`
	// Version is that of the notes when they were opened, 0 when there were none
	Version int `json:"version"`
} //	@name	http.releaseNotesRequestBody

// handleGetReleaseNotes gets the notes of a release
//
//	@Summary		Get Release Notes
//	@Description	get what was written about a release. A release without notes has version 0 and its name as the title.
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReleaseNotes}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/notes [get]
func (s *Service) handleGetReleaseNotes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}

		notes, err := s.WorkItemDataSvc.GetReleaseNotes(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get release notes", err)
			return
		}

		web.Success(w, http.StatusOK, notes, nil)
	}
}

// handleReleaseNotesSave writes the notes of a release
//
//	@Summary		Save Release Notes
//	@Description	writes what shipped in a release, for project admins. Changes to published notes are public at once.
//	@Description	The save is refused with 409 RELEASE_NOTES_CHANGED when the notes were saved since the version given.
//	@Tags			release
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string					true	"the project ID"
//	@Param			releaseId	path		string					true	"the release ID"
//	@Param			notes		body		releaseNotesRequestBody	true	"the notes"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ReleaseNotes}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/notes [put]
func (s *Service) handleReleaseNotesSave() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}
		var body releaseNotesRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		input := thunderdome.ReleaseNotesInput{Title: body.Title, Body: body.Body, Version: body.Version}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "validate release notes", err)
			return
		}
		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)

		notes, err := s.WorkItemDataSvc.SaveReleaseNotes(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "save release notes", err)
			return
		}

		web.Success(w, http.StatusOK, notes, nil)
	}
}

// handleGetReleaseNotesItems gets the delivered work items release notes can start from
//
//	@Summary		Get Release Notes Work Items
//	@Description	get the titles of a release's delivered, unarchived work items grouped by type, without sub-tasks,
//	@Description	requirements or incidents, for notes to start from
//	@Tags			release
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ReleaseNotesItemGroup}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/releases/{releaseId}/notes/work-items [get]
func (s *Service) handleGetReleaseNotesItems() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "releaseId")
		if !ok {
			return
		}

		groups, err := s.WorkItemDataSvc.ListReleaseNotesItems(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list release notes items", err)
			return
		}

		web.Success(w, http.StatusOK, groups, nil)
	}
}

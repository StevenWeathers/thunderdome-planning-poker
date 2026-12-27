package feedbackapi

import (
	"net/http"
	"strings"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// releaseNotesPageMax is the most published release notes one request lists
const releaseNotesPageMax = 50

// publicImages points the images in release notes at the portal, which serves them to anyone
func publicImages(notes *thunderdome.FeedbackReleaseNotes, projectID string, slug string) {
	notes.Body = strings.ReplaceAll(notes.Body,
		"/api/projects/"+projectID+"/images/", "/api/shared/feedback/"+slug+"/images/")
}

// handleGetPublicReleaseNotesList lists what shipped, for anyone who has the portal's address
//
//	@Summary		List Public Release Notes
//	@Description	lists the published release notes of a public feedback portal, newest release first, each with the
//	@Description	public ideas linked to the release or its work items
//	@Tags			feedback
//	@Produce		json
//	@Param			slug	path		string	true	"the portal's address"
//	@Param			limit	query		int		false	"how many, at most 50"
//	@Param			offset	query		int		false	"how many to skip"
//	@Success		200		{object}	http.standardJsonResponse{data=thunderdome.FeedbackReleaseNotesPage}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/release-notes [get]
func (s *Service) handleGetPublicReleaseNotesList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.ReadLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}
		limit, offset := web.LimitOffset(r)

		page, err := s.FeedbackDataSvc.ListPublicReleaseNotes(r.Context(), projectID, min(limit, releaseNotesPageMax),
			max(offset, 0))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list public release notes", err)
			return
		}
		for _, notes := range page.Entries {
			publicImages(notes, projectID, strings.ToLower(r.PathValue("slug")))
		}

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, page, nil)
	}
}

// handleGetPublicReleaseNotes gets what shipped in one release, for anyone who has the portal's address
//
//	@Summary		Get Public Release Notes
//	@Description	gets the published notes of one release from a public feedback portal
//	@Tags			feedback
//	@Produce		json
//	@Param			slug		path		string	true	"the portal's address"
//	@Param			releaseId	path		string	true	"the release ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.FeedbackReleaseNotes}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		429			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/release-notes/{releaseId} [get]
func (s *Service) handleGetPublicReleaseNotes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.ReadLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "releaseId")
		if !ok {
			return
		}

		notes, err := s.FeedbackDataSvc.GetPublicReleaseNotes(r.Context(), projectID, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get public release notes", err)
			return
		}
		publicImages(notes, projectID, strings.ToLower(r.PathValue("slug")))

		w.Header().Set("Cache-Control", "no-store")
		web.Success(w, http.StatusOK, notes, nil)
	}
}

// handleGetPublicReleaseNotesImage serves an image of published release notes
//
//	@Summary		Get Public Release Notes Image
//	@Description	gets an image shown by release notes published on a public feedback portal
//	@Tags			feedback
//	@Produce		png,jpeg,gif
//	@Param			slug	path		string	true	"the portal's address"
//	@Param			imageId	path		string	true	"the image ID"
//	@Success		200		{file}		file
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		429		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Router			/shared/feedback/{slug}/images/{imageId} [get]
func (s *Service) handleGetPublicReleaseNotesImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.feedbackAllowed(w, r, s.ImageLimiter) {
			return
		}
		projectID, ok := s.feedbackPortalProject(w, r)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "imageId")
		if !ok {
			return
		}

		published, err := s.FeedbackDataSvc.PublicReleaseNotesImage(r.Context(), projectID, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get public release notes image", err)
			return
		}
		if !published {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		}
		image, err := s.WorkItemDataSvc.GetImage(r.Context(), projectID, ids[0])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get public release notes image", err)
			return
		}

		web.ServeImage(w, image)
	}
}

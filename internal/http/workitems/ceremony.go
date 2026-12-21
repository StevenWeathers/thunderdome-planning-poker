package workitems

import (
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type ceremonyRequestBody struct {
	// CategoryID is the time category the time of the ceremony is logged against
	CategoryID string `json:"categoryId"`
	Title      string `json:"title"`
	// DurationMinutes is how long it takes, from 1 minute to a day
	DurationMinutes int `json:"durationMinutes"`
	// StartTime is the time of day it starts, HH:MM on a 24 hour clock, in TimeZone
	StartTime string `json:"startTime"`
	// TimeZone is an IANA zone such as America/New_York
	TimeZone string `json:"timeZone"`
	// Weekdays are the days it is held on, 0 for Sunday to 6 for Saturday
	Weekdays []int `json:"weekdays"`
	// IntervalWeeks is 1 for every week, 2 for every other week, up to 52, 1 when left out
	IntervalWeeks int `json:"intervalWeeks"`
	// StartDate is the first day it can be held, YYYY-MM-DD, and the weeks are counted from its Monday
	StartDate string `json:"startDate"`
	// EndDate is the last day it can be held, YYYY-MM-DD, left out when it has none
	EndDate string `json:"endDate"`
	// Active ceremonies are held, paused ones are not
	Active bool `json:"active"`
	// AllMembers asks everyone with access to the project, otherwise only AttendeeIDs
	AllMembers  bool     `json:"allMembers"`
	AttendeeIDs []string `json:"attendeeIds"`
} //	@name	http.ceremonyRequestBody

// ceremonyBody reads and checks the body of a request to make or change a ceremony
func (s *Service) ceremonyBody(w http.ResponseWriter, r *http.Request) (thunderdome.CeremonyInput, bool) {
	var body ceremonyRequestBody
	if !web.DecodeBody(w, r, &body) {
		return thunderdome.CeremonyInput{}, false
	}
	input := thunderdome.CeremonyInput{
		CategoryID: body.CategoryID, Title: body.Title, DurationMinutes: body.DurationMinutes, StartTime: body.StartTime,
		TimeZone: body.TimeZone, Weekdays: body.Weekdays, IntervalWeeks: body.IntervalWeeks, StartDate: body.StartDate,
		EndDate: body.EndDate, Active: body.Active, AllMembers: body.AllMembers, AttendeeIDs: body.AttendeeIDs,
	}
	if err := input.Normalize(); err != nil {
		s.failures().WorkItem(w, r, "read ceremony", err)
		return input, false
	}
	if validate.Var(strings.TrimSpace(input.CategoryID), "required,uuid") != nil {
		s.failures().WorkItem(w, r, "read ceremony", thunderdome.ErrCeremonyInvalid)
		return input, false
	}
	for _, id := range input.AttendeeIDs {
		if validate.Var(id, "required,uuid") != nil {
			s.failures().WorkItem(w, r, "read ceremony", thunderdome.ErrCeremonyInvalid)
			return input, false
		}
	}

	return input, true
}

// handleGetCeremonies gets the ceremonies a project holds
//
//	@Summary		Get Project Ceremonies
//	@Description	get the meetings the project holds again and again, such as a standup, by the time of day they start
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.ProjectCeremony}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies [get]
func (s *Service) handleGetCeremonies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		ceremonies, err := s.WorkItemDataSvc.ListCeremonies(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "list ceremonies", err)
			return
		}

		web.Success(w, http.StatusOK, ceremonies, nil)
	}
}

// handleCeremonyCreate adds a ceremony
//
//	@Summary		Create Project Ceremony
//	@Description	adds a meeting the project holds again and again, on picked weekdays every week or every N weeks, at a
//	@Description	time of day in a time zone. A project has at most 50. No time is logged until members confirm it.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			ceremony	body		ceremonyRequestBody	true	"the ceremony"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectCeremony}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies [post]
func (s *Service) handleCeremonyCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		input, ok := s.ceremonyBody(w, r)
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		ceremony, err := s.WorkItemDataSvc.CreateCeremony(r.Context(), ids[0], userID, input)
		if err != nil {
			s.failures().WorkItem(w, r, "create ceremony", err)
			return
		}

		web.Success(w, http.StatusOK, ceremony, nil)
	}
}

// handleCeremonyUpdate changes a ceremony
//
//	@Summary		Update Project Ceremony
//	@Description	changes a ceremony, pausing it with active false. Time already logged from it stays.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string				true	"the project ID"
//	@Param			ceremonyId	path		string				true	"the ceremony ID"
//	@Param			ceremony	body		ceremonyRequestBody	true	"the ceremony"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectCeremony}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId} [put]
func (s *Service) handleCeremonyUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}
		input, ok := s.ceremonyBody(w, r)
		if !ok {
			return
		}

		ceremony, err := s.WorkItemDataSvc.UpdateCeremony(r.Context(), ids[0], ids[1], input)
		if err != nil {
			s.failures().WorkItem(w, r, "update ceremony", err)
			return
		}

		web.Success(w, http.StatusOK, ceremony, nil)
	}
}

// handleCeremonyDelete removes a ceremony
//
//	@Summary		Delete Project Ceremony
//	@Description	removes a ceremony. Time already logged from it stays.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			ceremonyId	path		string	true	"the ceremony ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId} [delete]
func (s *Service) handleCeremonyDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteCeremony(r.Context(), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "delete ceremony", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetCeremonyOccurrences lists when a ceremony is held
//
//	@Summary		Get Project Ceremony Occurrences
//	@Description	lists the times a ceremony is held from the first to the last day, up to 366 days apart. The days are
//	@Description	dates in the ceremony's own time zone, and occurrences called off are listed as cancelled.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			ceremonyId	path		string	true	"the ceremony ID"
//	@Param			from		query		string	true	"the first day, YYYY-MM-DD"
//	@Param			to			query		string	true	"the last day, YYYY-MM-DD"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.CeremonyOccurrence}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId}/occurrences [get]
func (s *Service) handleGetCeremonyOccurrences() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}
		query := r.URL.Query()
		from, to, err := thunderdome.NewTimesheetRange(query.Get("from"), query.Get("to"))
		if err != nil {
			s.failures().WorkItem(w, r, "read ceremony occurrence days", err)
			return
		}

		ceremony, err := s.WorkItemDataSvc.GetCeremony(r.Context(), ids[0], ids[1])
		if err != nil {
			s.failures().WorkItem(w, r, "get ceremony", err)
			return
		}

		web.Success(w, http.StatusOK, ceremony.Occurrences(from, to), nil)
	}
}

// handleCeremonyOccurrenceCancel calls off one occurrence of a ceremony
//
//	@Summary		Cancel Project Ceremony Occurrence
//	@Description	calls off the ceremony on one day it would be held, such as a holiday, without ending the series
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			ceremonyId	path		string	true	"the ceremony ID"
//	@Param			date		path		string	true	"the day, YYYY-MM-DD, in the ceremony's time zone"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectCeremony}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId}/cancellations/{date} [put]
func (s *Service) handleCeremonyOccurrenceCancel() http.HandlerFunc {
	return s.ceremonyOccurrenceChange(true)
}

// handleCeremonyOccurrenceRestore brings back an occurrence that was called off
//
//	@Summary		Restore Project Ceremony Occurrence
//	@Description	brings back an occurrence of a ceremony that was called off
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			ceremonyId	path		string	true	"the ceremony ID"
//	@Param			date		path		string	true	"the day, YYYY-MM-DD, in the ceremony's time zone"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.ProjectCeremony}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId}/cancellations/{date} [delete]
func (s *Service) handleCeremonyOccurrenceRestore() http.HandlerFunc {
	return s.ceremonyOccurrenceChange(false)
}

func (s *Service) ceremonyOccurrenceChange(cancelled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}
		day, err := thunderdome.NewCeremonyOccurrenceDay(r.PathValue("date"))
		if err != nil {
			s.failures().WorkItem(w, r, "read ceremony occurrence day", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		ceremony, err := s.WorkItemDataSvc.CancelCeremonyOccurrence(r.Context(), ids[0], ids[1], day, userID, cancelled)
		if err != nil {
			s.failures().WorkItem(w, r, "change ceremony occurrence", err)
			return
		}

		web.Success(w, http.StatusOK, ceremony, nil)
	}
}

// handleGetPendingCeremonies lists the ceremonies the person is asked to confirm or skip
//
//	@Summary		Get Pending Project Ceremonies
//	@Description	lists the occurrences of the project's ceremonies the person is asked about, which ended within the last
//	@Description	14 days and haven't been confirmed or skipped. Nothing is logged until they confirm it.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.PendingCeremonyOccurrence}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremony-occurrences/pending [get]
func (s *Service) handleGetPendingCeremonies() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		pending, err := s.WorkItemDataSvc.ListPendingCeremonies(r.Context(), ids[0], userID, time.Now().UTC())
		if err != nil {
			s.failures().WorkItem(w, r, "list pending ceremonies", err)
			return
		}

		web.Success(w, http.StatusOK, pending, nil)
	}
}

type ceremonyConfirmRequestBody struct {
	// Minutes is how long they were there, the length of the ceremony when it is left out
	Minutes int `json:"minutes"`
}

// handleCeremonyOccurrenceConfirm logs the time of an occurrence the person attended
//
//	@Summary		Confirm Project Ceremony Occurrence
//	@Description	logs time for an occurrence of a ceremony the person attended, one of their pending ceremonies.
//	@Description	Minutes are the length of the ceremony unless given, up to 1440.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			ceremonyId	path		string						true	"the ceremony ID"
//	@Param			date		path		string						true	"the day, YYYY-MM-DD, in the ceremony's time zone"
//	@Param			body		body		ceremonyConfirmRequestBody	false	"the minutes"
//	@Success		201			{object}	http.standardJsonResponse{data=thunderdome.TimeEntry}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId}/occurrences/{date}/confirm [post]
func (s *Service) handleCeremonyOccurrenceConfirm() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}
		day, err := thunderdome.NewCeremonyOccurrenceDay(r.PathValue("date"))
		if err != nil {
			s.failures().WorkItem(w, r, "read ceremony occurrence day", err)
			return
		}
		var body ceremonyConfirmRequestBody
		// the minutes may be left out, along with the body
		if r.ContentLength != 0 && !web.DecodeBody(w, r, &body) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		entry, err := s.WorkItemDataSvc.ConfirmCeremonyOccurrence(r.Context(), ids[0], ids[1], userID, day, body.Minutes,
			time.Now().UTC())
		if err != nil {
			s.failures().WorkItem(w, r, "confirm ceremony occurrence", err)
			return
		}

		web.Success(w, http.StatusCreated, entry, nil)
	}
}

// handleCeremonyOccurrenceSkip records that the person didn't attend an occurrence
//
//	@Summary		Skip Project Ceremony Occurrence
//	@Description	records that the person didn't attend an occurrence of a ceremony, so it isn't asked about again
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			ceremonyId	path		string	true	"the ceremony ID"
//	@Param			date		path		string	true	"the day, YYYY-MM-DD, in the ceremony's time zone"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremonies/{ceremonyId}/occurrences/{date}/skip [post]
func (s *Service) handleCeremonyOccurrenceSkip() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "ceremonyId")
		if !ok {
			return
		}
		day, err := thunderdome.NewCeremonyOccurrenceDay(r.PathValue("date"))
		if err != nil {
			s.failures().WorkItem(w, r, "read ceremony occurrence day", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		if err := s.WorkItemDataSvc.SkipCeremonyOccurrence(r.Context(), ids[0], ids[1], userID, day,
			time.Now().UTC()); err != nil {
			s.failures().WorkItem(w, r, "skip ceremony occurrence", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetCeremonySettings gets how a project treats its ceremonies
//
//	@Summary		Get Project Ceremony Settings
//	@Description	gets whether the time of scheduled ceremonies is taken from the sprint capacity of the members
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CeremonySettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremony-settings [get]
func (s *Service) handleGetCeremonySettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		settings, err := s.WorkItemDataSvc.GetCeremonySettings(r.Context(), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "get ceremony settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

// handleSetCeremonySettings sets how a project treats its ceremonies
//
//	@Summary		Update Project Ceremony Settings
//	@Description	sets whether the time of scheduled ceremonies is taken from the sprint capacity of the members. It is
//	@Description	off until an admin turns it on, and then hours and points both shrink by the share the ceremonies take.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			body		body		thunderdome.CeremonySettings	true	"the settings"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.CeremonySettings}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/ceremony-settings [put]
func (s *Service) handleSetCeremonySettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		var settings thunderdome.CeremonySettings
		if !web.DecodeBody(w, r, &settings) {
			return
		}

		if err := s.WorkItemDataSvc.SetCeremonySettings(r.Context(), ids[0], settings); err != nil {
			s.failures().WorkItem(w, r, "set ceremony settings", err)
			return
		}

		web.Success(w, http.StatusOK, settings, nil)
	}
}

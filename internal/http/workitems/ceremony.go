package workitems

import (
	"net/http"
	"strings"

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

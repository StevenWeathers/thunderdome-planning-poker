package projectapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type incidentUpdateRequestBody struct {
	Severity        *string    `json:"severity"`
	StartedAt       *time.Time `json:"startedAt"`
	DetectedAt      *time.Time `json:"detectedAt"`
	ResolvedAt      *time.Time `json:"resolvedAt"`
	ClearResolvedAt bool       `json:"clearResolvedAt"`
	LeadID          *string    `json:"leadId"`
	ServiceIDs      *[]string  `json:"serviceIds"`
	// PostmortemPageID is the wiki page of the project the postmortem is written in, empty to unlink it
	PostmortemPageID *string `json:"postmortemPageId"`
	// RunbookIDs are the wiki pages of the runbooks that were used, which replace those listed
	RunbookIDs *[]string `json:"runbookIds"`
} //	@name	http.incidentUpdateRequestBody

type incidentEventAddRequestBody struct {
	OccurredAt time.Time `json:"occurredAt"`
	Note       string    `json:"note"`
} //	@name	http.incidentEventAddRequestBody

type incidentEventUpdateRequestBody struct {
	OccurredAt *time.Time `json:"occurredAt"`
	Note       *string    `json:"note"`
} //	@name	http.incidentEventUpdateRequestBody

type incidentActionAddRequestBody struct {
	Title string `json:"title"`
} //	@name	http.incidentActionAddRequestBody

// handleGetItemIncident gets what an incident work item holds
//
//	@Summary		Get Item Incident
//	@Description	gets the severity, the times it started, was detected and was resolved, the lead, the affected services,
//	@Description	the runbooks used and the postmortem page of an incident work item, with how long it took to detect and resolve. The item must be
//	@Description	of the incident type.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Incident}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident [get]
func (s *Service) handleGetItemIncident() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		incident, err := s.WorkItemDataSvc.GetItemIncident(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get item incident", err)
			return
		}

		web.Success(w, http.StatusOK, incident, nil)
	}
}

// handleItemIncidentUpdate changes an incident work item
//
//	@Summary		Update Item Incident
//	@Description	changes an incident's severity (sev1 is the worst to sev4), the times it started and was detected, which
//	@Description	may not come after it was detected, who leads it, the services of the catalog it affects, or the wiki page of
//	@Description	the project its postmortem is written in, or the runbooks, wiki pages, that were used to respond to it. It is
//	@Description	resolved when its status is moved to one that is done, which sets the time, and reopened when moved back, but
//	@Description	the time may be set or cleared here. What isn't sent stays as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			incident	body		incidentUpdateRequestBody	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Incident}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident [put]
func (s *Service) handleItemIncidentUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body incidentUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		input := thunderdome.IncidentInput{
			Severity: body.Severity, StartedAt: body.StartedAt, DetectedAt: body.DetectedAt, ResolvedAt: body.ResolvedAt,
			ClearResolvedAt: body.ClearResolvedAt, LeadID: body.LeadID, ServiceIDs: body.ServiceIDs,
			PostmortemPageID: body.PostmortemPageID, RunbookIDs: body.RunbookIDs,
		}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update item incident", err)
			return
		}
		for _, id := range []*string{body.LeadID, body.PostmortemPageID} {
			if id == nil || *id == "" {
				continue
			}
			if err := validate.Var(*id, "uuid"); err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update item incident", thunderdome.ErrIncidentInvalid)
				return
			}
		}
		if body.ServiceIDs != nil {
			for _, id := range *body.ServiceIDs {
				if err := validate.Var(id, "uuid"); err != nil {
					failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update item incident", thunderdome.ErrIncidentInvalid)
					return
				}
			}
		}
		if body.RunbookIDs != nil {
			for _, id := range *body.RunbookIDs {
				if err := validate.Var(id, "uuid"); err != nil {
					failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update item incident", thunderdome.ErrIncidentInvalid)
					return
				}
			}
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		incident, err := s.WorkItemDataSvc.UpdateItemIncident(r.Context(), ids[0], ids[1], userID, access.ItemViewer(r), input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update item incident", err)
			return
		}

		web.Success(w, http.StatusOK, incident, nil)
	}
}

// handleGetIncidentEvents gets the timeline of an incident
//
//	@Summary		Get Incident Timeline
//	@Description	gets the notes of an incident's timeline, the earliest first, each with the time it happened
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.IncidentEvent}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/events [get]
func (s *Service) handleGetIncidentEvents() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		events, err := s.WorkItemDataSvc.ListIncidentEvents(r.Context(), ids[0], ids[1])
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list incident events", err)
			return
		}

		web.Success(w, http.StatusOK, events, nil)
	}
}

// handleIncidentEventAdd adds a note to the timeline of an incident
//
//	@Summary		Add Incident Timeline Note
//	@Description	adds a note of up to 1000 characters to an incident's timeline, at the time it happened. An incident has
//	@Description	at most 200.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			event		body		incidentEventAddRequestBody	true	"the note"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.IncidentEvent}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/events [post]
func (s *Service) handleIncidentEventAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body incidentEventAddRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		input := thunderdome.IncidentEventInput{OccurredAt: body.OccurredAt, Note: body.Note}
		if err := input.Normalize(); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "add incident event", err)
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		event, err := s.WorkItemDataSvc.AddIncidentEvent(r.Context(), ids[0], ids[1], userID, input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "add incident event", err)
			return
		}

		web.Success(w, http.StatusOK, event, nil)
	}
}

// handleIncidentEventUpdate changes a note of the timeline of an incident
//
//	@Summary		Update Incident Timeline Note
//	@Description	changes the time or the text of a note of an incident's timeline. What isn't sent stays as it is.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the item ID"
//	@Param			eventId		path		string							true	"the note ID"
//	@Param			event		body		incidentEventUpdateRequestBody	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.IncidentEvent}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/events/{eventId} [put]
func (s *Service) handleIncidentEventUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "eventId")
		if !ok {
			return
		}
		var body incidentEventUpdateRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		patch := thunderdome.IncidentEventPatch{OccurredAt: body.OccurredAt}
		if body.OccurredAt != nil && body.OccurredAt.IsZero() {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update incident event", thunderdome.ErrIncidentEventInvalid)
			return
		}
		if body.Note != nil {
			note, err := thunderdome.NormalizeIncidentEventNote(*body.Note)
			if err != nil {
				failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update incident event", err)
				return
			}
			patch.Note = &note
		}

		event, err := s.WorkItemDataSvc.UpdateIncidentEvent(r.Context(), ids[0], ids[1], ids[2], patch)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "update incident event", err)
			return
		}

		web.Success(w, http.StatusOK, event, nil)
	}
}

// handleIncidentEventDelete removes a note from the timeline of an incident
//
//	@Summary		Delete Incident Timeline Note
//	@Description	removes a note from an incident's timeline
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Param			eventId		path		string	true	"the note ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/events/{eventId} [delete]
func (s *Service) handleIncidentEventDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId", "eventId")
		if !ok {
			return
		}

		if err := s.WorkItemDataSvc.DeleteIncidentEvent(r.Context(), ids[0], ids[1], ids[2]); err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "delete incident event", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetIncidentActions gets the work items made from an incident's postmortem
//
//	@Summary		Get Incident Action Items
//	@Description	gets the work items made from an incident's postmortem, with their status. Of one in a project the user
//	@Description	can't open only the key is given, marked restricted.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.IncidentAction}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/actions [get]
func (s *Service) handleGetIncidentActions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		actions, err := s.WorkItemDataSvc.ListIncidentActions(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list incident actions", err)
			return
		}

		web.Success(w, http.StatusOK, actions, nil)
	}
}

// handleIncidentActionAdd makes a work item from an incident's postmortem
//
//	@Summary		Create Incident Action Item
//	@Description	makes a work item in the incident's project from its postmortem, as a retro's action item makes one,
//	@Description	of the task type where the project has it, and keeps it with the incident. An incident has at most 50.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string							true	"the project ID"
//	@Param			itemId		path		string							true	"the incident's item ID"
//	@Param			action		body		incidentActionAddRequestBody	true	"the title of the work item"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.IncidentAction}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/actions [post]
func (s *Service) handleIncidentActionAdd() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var body incidentActionAddRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		input := thunderdome.IncidentActionInput{Title: body.Title}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		action, err := s.WorkItemDataSvc.CreateIncidentAction(r.Context(), ids[0], ids[1], userID, access.ItemViewer(r), input)
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "create incident action", err)
			return
		}

		web.Success(w, http.StatusOK, action, nil)
	}
}

// handleGetIncidentRunbooks gets the runbooks an incident can be said to have used
//
//	@Summary		Get Incident Runbooks
//	@Description	gets the runbooks the user can read that the incident can be said to have used: those of the project's wiki
//	@Description	and those for a service the project is linked to or the incident affects, the ones for the services it
//	@Description	affects first. Each says its severity, when it was tested and whether its page is verified.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.IncidentRunbook}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/incident/runbooks [get]
func (s *Service) handleGetIncidentRunbooks() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}

		runbooks, err := s.WorkItemDataSvc.ListIncidentRunbooks(r.Context(), ids[0], ids[1], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list incident runbooks", err)
			return
		}

		web.Success(w, http.StatusOK, runbooks, nil)
	}
}

// handleGetIncidentServices gets the services an incident of a project can affect
//
//	@Summary		Get Incident Services
//	@Description	gets the services of the catalog the project is linked to that the user can see, which an incident of the
//	@Description	project can be said to affect
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.IncidentService}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/incident-services [get]
func (s *Service) handleGetIncidentServices() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}

		services, err := s.WorkItemDataSvc.ListIncidentServices(r.Context(), ids[0], access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "list incident services", err)
			return
		}

		web.Success(w, http.StatusOK, services, nil)
	}
}

// handleGetProjectIncidentReport reports on a project's incidents
//
//	@Summary		Get Project Incident Report
//	@Description	counts the incidents of a project detected in the last days, 90 unless asked for another, up to 730: how
//	@Description	many by severity and by month, the mean time to detect and to resolve them, the services with more than one
//	@Description	incident, and the incidents themselves, up to 500, newest first. Archived incidents are left out.
//	@Tags			workItem
//	@Produce		json
//	@Param			projectId	path		string	true	"the project ID"
//	@Param			days		query		int		false	"how many days back to count from, 1 to 730"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.IncidentReport}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/incidents/report [get]
func (s *Service) handleGetProjectIncidentReport() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId")
		if !ok {
			return
		}
		days := thunderdome.IncidentReportDefaultDays
		if value := r.URL.Query().Get("days"); value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil || parsed < 1 || parsed > thunderdome.IncidentReportMaxDays {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "invalid days"))
				return
			}
			days = parsed
		}

		report, err := s.WorkItemDataSvc.GetIncidentReport(r.Context(), ids[0], days, access.ItemViewer(r))
		if err != nil {
			failure.Reporter{Logger: s.Logger}.WorkItem(w, r, "get incident report", err)
			return
		}

		web.Success(w, http.StatusOK, report, nil)
	}
}

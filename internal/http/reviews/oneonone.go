package reviews

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type oneOnOneRequestBody struct {
	OrganizationID string `json:"organizationId" validate:"required,uuid"`
	UserID         string `json:"userId" validate:"required,uuid"`
	// Frequency is empty for a 1:1 that doesn't recur
	Frequency string `json:"frequency" validate:"omitempty,oneof=weekly biweekly monthly"`
	// Date of the first meeting, YYYY-MM-DD
	Date string `json:"date" validate:"required,datetime=2006-01-02"`
} //	@name	http.oneOnOneRequestBody

type oneOnOneFrequencyRequestBody struct {
	Frequency string `json:"frequency" validate:"omitempty,oneof=weekly biweekly monthly"`
} //	@name	http.oneOnOneFrequencyRequestBody

type oneOnOneMeetingRequestBody struct {
	Date string `json:"date" validate:"required,datetime=2006-01-02"`
} //	@name	http.oneOnOneMeetingRequestBody

type oneOnOneItemRequestBody struct {
	Kind    string `json:"kind" validate:"required,oneof=topic action"`
	Content string `json:"content"`
	// AssigneeID is who an action is for, one of the two, empty for neither
	AssigneeID string `json:"assigneeId" validate:"omitempty,uuid"`
	// RefType and RefID bring a goal, shoutout, feedback or growth action that both can read
	RefType string `json:"refType" validate:"omitempty,oneof=goal shoutout feedback growth"`
	RefID   string `json:"refId" validate:"omitempty,uuid"`
} //	@name	http.oneOnOneItemRequestBody

type oneOnOneDoneRequestBody struct {
	Done bool `json:"done"`
} //	@name	http.oneOnOneDoneRequestBody

type oneOnOneNoteRequestBody struct {
	Content string `json:"content"`
} //	@name	http.oneOnOneNoteRequestBody

// registerOneOnOneRoutes adds the routes of 1:1s. The data service lets only the two people of one reach it.
func (s *Service) registerOneOnOneRoutes(router *http.ServeMux, prefix string) {
	route := func(method string, path string, h http.HandlerFunc) {
		router.Handle(method+" "+prefix+"/api"+path, s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h)))
	}

	route("GET", "/one-on-one-organizations", s.handleGetOneOnOneOrganizations())
	route("GET", "/one-on-one-organizations/{orgId}/people", s.handleGetOneOnOnePeople())
	route("GET", "/one-on-ones", s.handleGetOneOnOnes())
	route("POST", "/one-on-ones", s.handleCreateOneOnOne())
	route("GET", "/one-on-ones/{oneOnOneId}", s.handleGetOneOnOne())
	route("PUT", "/one-on-ones/{oneOnOneId}", s.handleUpdateOneOnOne())
	route("POST", "/one-on-ones/{oneOnOneId}/accept", s.handleAcceptOneOnOne())
	route("DELETE", "/one-on-ones/{oneOnOneId}/request", s.handleRefuseOneOnOne())
	route("GET", "/one-on-ones/{oneOnOneId}/talking-points", s.handleGetOneOnOneTalkingPoints())
	route("POST", "/one-on-ones/{oneOnOneId}/meetings", s.handleCreateOneOnOneMeeting())
	route("PUT", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}", s.handleUpdateOneOnOneMeeting())
	route("POST", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}/close", s.handleCloseOneOnOneMeeting())
	route("PUT", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}/note", s.handleSaveOneOnOneNote())
	route("POST", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items", s.handleCreateOneOnOneItem())
	route("PUT", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items/{itemId}", s.handleUpdateOneOnOneItem())
	route("DELETE", "/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items/{itemId}", s.handleDeleteOneOnOneItem())
} //	@name	http.oneOnOneNoteRequestBody

// respondOneOnOne answers a change with the 1:1 as it now is
func (s *Service) respondOneOnOne(w http.ResponseWriter, r *http.Request, id string) {
	found, err := s.OneOnOneDataSvc.Get(r.Context(), web.SessionUserID(r), id)
	if err != nil {
		s.failures().WorkItem(w, r, "get one on one", err)
		return
	}

	web.Success(w, http.StatusOK, found, nil)
}

// handleGetOneOnOneOrganizations lists where 1:1s are
//
//	@Summary		Get 1:1 Organizations
//	@Description	the organizations the person has 1:1s in
//	@Tags			one-on-one
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.OneOnOneOrganization}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Failure		409	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-one-organizations [get]
func (s *Service) handleGetOneOnOneOrganizations() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := s.OneOnOneDataSvc.Organizations(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.failures().WorkItem(w, r, "handleGetOneOnOneOrganizations", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetOneOnOnePeople lists who a 1:1 can be started with
//
//	@Summary		Get 1:1 People
//	@Description	the members of the organization the person can start a 1:1 with, and whether they are linked by who reports to whom
//	@Tags			one-on-one
//	@Produce		json
//	@Param			orgId	path		string	true	"the organization ID"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.OneOnOnePerson}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		403		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		409		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-one-organizations/{orgId}/people [get]
func (s *Service) handleGetOneOnOnePeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "orgId")
		if !ok {
			return
		}

		found, err := s.OneOnOneDataSvc.People(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "handleGetOneOnOnePeople", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetOneOnOnes lists the person's 1:1s
//
//	@Summary		Get 1:1s
//	@Description	the 1:1s and requests of the person
//	@Tags			one-on-one
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.OneOnOne}
//	@Failure		400	{object}	http.standardJsonResponse{}
//	@Failure		403	{object}	http.standardJsonResponse{}
//	@Failure		404	{object}	http.standardJsonResponse{}
//	@Failure		409	{object}	http.standardJsonResponse{}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones [get]
func (s *Service) handleGetOneOnOnes() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		found, err := s.OneOnOneDataSvc.List(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.failures().WorkItem(w, r, "handleGetOneOnOnes", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetOneOnOne gets a 1:1
//
//	@Summary		Get 1:1
//	@Description	a 1:1 of the person's with its latest meetings, items and the person's own notes
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId} [get]
func (s *Service) handleGetOneOnOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}

		found, err := s.OneOnOneDataSvc.Get(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "handleGetOneOnOne", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleGetOneOnOneTalkingPoints lists what can be brought to talk about
//
//	@Summary		Get 1:1 Talking Points
//	@Description	the goals, shoutouts and feedback that both people can already read
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Success		200			{object}	http.standardJsonResponse{data=[]thunderdome.OneOnOneTalkingPoint}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/talking-points [get]
func (s *Service) handleGetOneOnOneTalkingPoints() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}

		found, err := s.OneOnOneDataSvc.TalkingPoints(r.Context(), web.SessionUserID(r), ids[0])
		if err != nil {
			s.failures().WorkItem(w, r, "handleGetOneOnOneTalkingPoints", err)
			return
		}

		web.Success(w, http.StatusOK, found, nil)
	}
}

// handleCreateOneOnOne starts a 1:1
//
//	@Summary		Create 1:1
//	@Description	starts a 1:1. Those linked by who reports to whom start at once, others once the other agrees.
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOne	body		oneOnOneRequestBody	true	"who and when"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones [post]
func (s *Service) handleCreateOneOnOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body oneOnOneRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		id, err := s.OneOnOneDataSvc.Create(r.Context(), web.SessionUserID(r), body.OrganizationID, body.UserID,
			body.Frequency, body.Date)
		if err != nil {
			s.failures().WorkItem(w, r, "handleCreateOneOnOne", err)
			return
		}
		s.respondOneOnOne(w, r, id)
	}
}

// handleUpdateOneOnOne changes how often a 1:1 recurs
//
//	@Summary		Update 1:1
//	@Description	changes how often a 1:1 recurs
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string							true	"the 1:1 ID"
//	@Param			oneOnOne	body		oneOnOneFrequencyRequestBody	true	"how often"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId} [put]
func (s *Service) handleUpdateOneOnOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}
		var body oneOnOneFrequencyRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OneOnOneDataSvc.SetFrequency(r.Context(), web.SessionUserID(r), ids[0], body.Frequency); err != nil {
			s.failures().WorkItem(w, r, "handleUpdateOneOnOne", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleAcceptOneOnOne agrees to a 1:1
//
//	@Summary		Accept 1:1
//	@Description	agrees to a 1:1 the other person asked for
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/accept [post]
func (s *Service) handleAcceptOneOnOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}

		if err := s.OneOnOneDataSvc.Accept(r.Context(), web.SessionUserID(r), ids[0]); err != nil {
			s.failures().WorkItem(w, r, "handleAcceptOneOnOne", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleRefuseOneOnOne declines or takes back a request
//
//	@Summary		Delete 1:1 Request
//	@Description	declines a requested 1:1, or takes back the request. Past meetings are kept.
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/request [delete]
func (s *Service) handleRefuseOneOnOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}

		if err := s.OneOnOneDataSvc.Refuse(r.Context(), web.SessionUserID(r), ids[0]); err != nil {
			s.failures().WorkItem(w, r, "handleRefuseOneOnOne", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleCreateOneOnOneMeeting plans the next meeting
//
//	@Summary		Create 1:1 Meeting
//	@Description	plans a meeting where none is open, carrying over unfinished actions
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string						true	"the 1:1 ID"
//	@Param			meeting		body		oneOnOneMeetingRequestBody	true	"when"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings [post]
func (s *Service) handleCreateOneOnOneMeeting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId")
		if !ok {
			return
		}
		var body oneOnOneMeetingRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OneOnOneDataSvc.AddMeeting(r.Context(), web.SessionUserID(r), ids[0], body.Date); err != nil {
			s.failures().WorkItem(w, r, "handleCreateOneOnOneMeeting", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleUpdateOneOnOneMeeting moves the open meeting
//
//	@Summary		Update 1:1 Meeting
//	@Description	changes the date of the open meeting
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string						true	"the 1:1 ID"
//	@Param			meetingId	path		string						true	"the meeting ID"
//	@Param			meeting		body		oneOnOneMeetingRequestBody	true	"when"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId} [put]
func (s *Service) handleUpdateOneOnOneMeeting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId")
		if !ok {
			return
		}
		var body oneOnOneMeetingRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OneOnOneDataSvc.SetMeetingDate(r.Context(), web.SessionUserID(r), ids[0], ids[1], body.Date); err != nil {
			s.failures().WorkItem(w, r, "handleUpdateOneOnOneMeeting", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleCloseOneOnOneMeeting marks a meeting held
//
//	@Summary		Close 1:1 Meeting
//	@Description	marks a meeting held, and plans the next of a 1:1 that recurs
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Param			meetingId	path		string	true	"the meeting ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId}/close [post]
func (s *Service) handleCloseOneOnOneMeeting() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId")
		if !ok {
			return
		}

		if err := s.OneOnOneDataSvc.CloseMeeting(r.Context(), web.SessionUserID(r), ids[0], ids[1]); err != nil {
			s.failures().WorkItem(w, r, "handleCloseOneOnOneMeeting", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleSaveOneOnOneNote keeps the person's private note
//
//	@Summary		Save 1:1 Note
//	@Description	saves the person's private note of a meeting, which nobody else reads. Empty removes it.
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string					true	"the 1:1 ID"
//	@Param			meetingId	path		string					true	"the meeting ID"
//	@Param			note		body		oneOnOneNoteRequestBody	true	"the note"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId}/note [put]
func (s *Service) handleSaveOneOnOneNote() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId")
		if !ok {
			return
		}
		var body oneOnOneNoteRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OneOnOneDataSvc.SaveNote(r.Context(), web.SessionUserID(r), ids[0], ids[1], body.Content); err != nil {
			s.failures().WorkItem(w, r, "handleSaveOneOnOneNote", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleCreateOneOnOneItem adds a topic or action
//
//	@Summary		Create 1:1 Item
//	@Description	adds an agenda topic or action item to the open meeting
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string					true	"the 1:1 ID"
//	@Param			meetingId	path		string					true	"the meeting ID"
//	@Param			item		body		oneOnOneItemRequestBody	true	"the item"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items [post]
func (s *Service) handleCreateOneOnOneItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId")
		if !ok {
			return
		}
		var body oneOnOneItemRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		input := thunderdome.OneOnOneItemInput{Kind: body.Kind, Content: body.Content, AssigneeID: body.AssigneeID,
			RefType: body.RefType, RefID: body.RefID}
		if err := input.Normalize(); err != nil {
			s.failures().WorkItem(w, r, "validate one on one item", err)
			return
		}

		if err := s.OneOnOneDataSvc.AddItem(r.Context(), web.SessionUserID(r), ids[0], ids[1], input); err != nil {
			s.failures().WorkItem(w, r, "handleCreateOneOnOneItem", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleUpdateOneOnOneItem ticks an item
//
//	@Summary		Update 1:1 Item
//	@Description	marks a topic or action done or not
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string					true	"the 1:1 ID"
//	@Param			meetingId	path		string					true	"the meeting ID"
//	@Param			itemId		path		string					true	"the item ID"
//	@Param			item		body		oneOnOneDoneRequestBody	true	"whether done"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items/{itemId} [put]
func (s *Service) handleUpdateOneOnOneItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId", "itemId")
		if !ok {
			return
		}
		var body oneOnOneDoneRequestBody
		if !web.DecodeBody(w, r, &body) {
			return
		}
		if err := validate.Struct(body); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		if err := s.OneOnOneDataSvc.SetItemDone(r.Context(), web.SessionUserID(r), ids[0], ids[1], ids[2], body.Done); err != nil {
			s.failures().WorkItem(w, r, "handleUpdateOneOnOneItem", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

// handleDeleteOneOnOneItem removes an item
//
//	@Summary		Delete 1:1 Item
//	@Description	removes a topic or action the person added to the open meeting
//	@Tags			one-on-one
//	@Produce		json
//	@Param			oneOnOneId	path		string	true	"the 1:1 ID"
//	@Param			meetingId	path		string	true	"the meeting ID"
//	@Param			itemId		path		string	true	"the item ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.OneOnOneDetail}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/one-on-ones/{oneOnOneId}/meetings/{meetingId}/items/{itemId} [delete]
func (s *Service) handleDeleteOneOnOneItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "oneOnOneId", "meetingId", "itemId")
		if !ok {
			return
		}

		if err := s.OneOnOneDataSvc.DeleteItem(r.Context(), web.SessionUserID(r), ids[0], ids[1], ids[2]); err != nil {
			s.failures().WorkItem(w, r, "handleDeleteOneOnOneItem", err)
			return
		}
		s.respondOneOnOne(w, r, ids[0])
	}
}

package reviews

import (
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

const privateFeedbackMaxLimit = 100

type privateFeedbackSendRequestBody struct {
	RecipientID string `json:"recipientId" validate:"required,uuid"`
	// Message is plain text of up to 2000 characters
	Message string `json:"message" validate:"required"`
	// RequestID is the request this answers, which the recipient made of the sender
	RequestID string `json:"requestId" validate:"omitempty,uuid"`
	// ShareWithLead also gives it to who the recipient reports to
	ShareWithLead bool `json:"shareWithLead"`
} //	@name	http.privateFeedbackSendRequestBody

type privateFeedbackAskRequestBody struct {
	UserIDs []string `json:"userIds" validate:"required,min=1,max=10,dive,uuid"`
	// Message is what to give feedback on, plain text of up to 500 characters
	Message string `json:"message"`
	// AboutID is someone the sender leads, to ask about them rather than oneself, in the organization named
	AboutID        string `json:"aboutId" validate:"omitempty,uuid"`
	OrganizationID string `json:"organizationId" validate:"required_with=AboutID,omitempty,uuid"`
} //	@name	http.privateFeedbackAskRequestBody

func (s *Service) registerPrivateFeedbackRoutes(router *http.ServeMux, prefix string) {
	handle := func(pattern string, path string, h http.HandlerFunc) {
		router.Handle(pattern+" "+prefix+"/api/private-feedback"+path, s.Guard.UserOnly(s.Guard.RegisteredUserOnly(h)))
	}
	handle("GET", "", s.handlePrivateFeedbackList())
	handle("POST", "", s.handlePrivateFeedbackSend())
	handle("GET", "/people", s.handlePrivateFeedbackPeople())
	handle("GET", "/subjects", s.handlePrivateFeedbackSubjects())
	handle("POST", "/{feedbackId}/read", s.handlePrivateFeedbackRead())
	handle("DELETE", "/{feedbackId}", s.handlePrivateFeedbackWithdraw())
	handle("GET", "/requests", s.handlePrivateFeedbackRequests())
	handle("POST", "/requests", s.handlePrivateFeedbackAsk())
	handle("DELETE", "/requests/{requestId}", s.handlePrivateFeedbackRequestRemove())
} //	@name	http.privateFeedbackAskRequestBody

func (s *Service) privateFeedbackFailure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrPrivateFeedbackInvalid),
		errors.Is(err, thunderdome.ErrPrivateFeedbackRecipientInvalid),
		errors.Is(err, thunderdome.ErrPrivateFeedbackNoLead):
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
	case errors.Is(err, thunderdome.ErrPrivateFeedbackNotFound):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrPrivateFeedbackAlreadyRead):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// privateFeedbackBody reads, trims and checks a request body
func (s *Service) privateFeedbackBody(w http.ResponseWriter, r *http.Request, into any) bool {
	if !web.DecodeBody(w, r, into) {
		return false
	}
	switch body := into.(type) {
	case *privateFeedbackSendRequestBody:
		body.Message = strings.TrimSpace(body.Message)
	case *privateFeedbackAskRequestBody:
		body.Message = strings.TrimSpace(body.Message)
	}
	if err := validate.Struct(into); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return false
	}

	return true
}

// privateFeedbackID checks an ID named in the path
func (s *Service) privateFeedbackID(w http.ResponseWriter, r *http.Request, name string) (string, bool) {
	id := r.PathValue(name)
	if err := validate.Var(id, "required,uuid"); err != nil {
		web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
		return "", false
	}

	return id, true
}

// handlePrivateFeedbackList lists the feedback the user received or sent
//
//	@Summary		Get Private Feedback
//	@Description	lists the private feedback the signed in user received, sent, or had shared with them as someone
//	@Description	the recipient reports to, newest first. Others' feedback that hasn't been opened comes without its
//	@Description	message.
//	@Tags			private-feedback
//	@Produce		json
//	@Param			box		query		string	true	"received, sent or shared"
//	@Param			limit	query		int		false	"Max number of results to return, up to 100"
//	@Param			offset	query		int		false	"Starting point to return rows from"
//	@Success		200		{object}	http.standardJsonResponse{data=[]thunderdome.PrivateFeedback,meta=http.pagination}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback [get]
func (s *Service) handlePrivateFeedbackList() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, offset := web.LimitOffset(r)
		limit = min(limit, privateFeedbackMaxLimit)
		box := r.URL.Query().Get("box")
		if err := validate.Var(box, "required,oneof=received sent shared"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		entries, count, err := s.PrivateFeedbackDataSvc.PrivateFeedbackList(r.Context(), web.SessionUserID(r), box, limit, offset)
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackList", err)
			return
		}

		web.Success(w, http.StatusOK, entries, &web.Pagination{Count: count, Limit: limit, Offset: offset})
	}
}

// handlePrivateFeedbackSend sends feedback to a colleague
//
//	@Summary		Send Private Feedback
//	@Description	sends a private note to someone who shares a team, department or organization with the signed in
//	@Description	user. It can't be changed once sent. It can also be shared with who the recipient reports to.
//	@Tags			private-feedback
//	@Accept			json
//	@Produce		json
//	@Param			feedback	body		privateFeedbackSendRequestBody	true	"the feedback"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback [post]
func (s *Service) handlePrivateFeedbackSend() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := privateFeedbackSendRequestBody{}
		if !s.privateFeedbackBody(w, r, &body) {
			return
		}

		id, err := s.PrivateFeedbackDataSvc.PrivateFeedbackSend(r.Context(), web.SessionUserID(r),
			body.RecipientID, body.Message, body.RequestID, body.ShareWithLead)
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackSend", err)
			return
		}

		web.Success(w, http.StatusOK, map[string]string{"id": id}, nil)
	}
}

// handlePrivateFeedbackPeople lists who the user can send and ask for feedback
//
//	@Summary		Get Private Feedback People
//	@Description	lists who the signed in user can send feedback to and ask for it
//	@Tags			private-feedback
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.PrivateFeedbackUser}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/people [get]
func (s *Service) handlePrivateFeedbackPeople() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		people, err := s.PrivateFeedbackDataSvc.PrivateFeedbackPeople(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackPeople", err)
			return
		}

		web.Success(w, http.StatusOK, people, nil)
	}
}

// handlePrivateFeedbackSubjects lists who the user can ask others about
//
//	@Summary		Get Private Feedback Subjects
//	@Description	lists who the signed in user can ask others about, being their lead under a role that allows it,
//	@Description	and who can be asked about each
//	@Tags			private-feedback
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=[]thunderdome.PrivateFeedbackSubject}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/subjects [get]
func (s *Service) handlePrivateFeedbackSubjects() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subjects, err := s.PrivateFeedbackDataSvc.PrivateFeedbackSubjects(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackSubjects", err)
			return
		}

		web.Success(w, http.StatusOK, subjects, nil)
	}
}

// handlePrivateFeedbackRead opens received feedback
//
//	@Summary		Read Private Feedback
//	@Description	opens feedback the signed in user received or had shared with them, after which its author can't withdraw it
//	@Tags			private-feedback
//	@Produce		json
//	@Param			feedbackId	path		string	true	"the feedback ID"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.PrivateFeedback}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/{feedbackId}/read [post]
func (s *Service) handlePrivateFeedbackRead() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.privateFeedbackID(w, r, "feedbackId")
		if !ok {
			return
		}

		entry, err := s.PrivateFeedbackDataSvc.PrivateFeedbackRead(r.Context(), web.SessionUserID(r), id)
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackRead", err)
			return
		}

		web.Success(w, http.StatusOK, entry, nil)
	}
}

// handlePrivateFeedbackWithdraw takes back unread feedback
//
//	@Summary		Withdraw Private Feedback
//	@Description	takes back feedback the signed in user sent, only until it has been read
//	@Tags			private-feedback
//	@Produce		json
//	@Param			feedbackId	path		string	true	"the feedback ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/{feedbackId} [delete]
func (s *Service) handlePrivateFeedbackWithdraw() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.privateFeedbackID(w, r, "feedbackId")
		if !ok {
			return
		}

		if err := s.PrivateFeedbackDataSvc.PrivateFeedbackWithdraw(r.Context(), web.SessionUserID(r), id); err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackWithdraw", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handlePrivateFeedbackRequests lists the requests still waiting
//
//	@Summary		Get Private Feedback Requests
//	@Description	lists the unanswered requests for feedback made of and by the signed in user
//	@Tags			private-feedback
//	@Produce		json
//	@Success		200	{object}	http.standardJsonResponse{data=thunderdome.PrivateFeedbackRequests}
//	@Failure		500	{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/requests [get]
func (s *Service) handlePrivateFeedbackRequests() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requests, err := s.PrivateFeedbackDataSvc.PrivateFeedbackRequests(r.Context(), web.SessionUserID(r))
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackRequests", err)
			return
		}

		web.Success(w, http.StatusOK, requests, nil)
	}
}

// handlePrivateFeedbackAsk asks colleagues for feedback
//
//	@Summary		Ask For Private Feedback
//	@Description	asks up to 10 colleagues for feedback about the signed in user, or about someone they lead under a
//	@Description	role that allows it. Asking someone again replaces what was asked.
//	@Tags			private-feedback
//	@Accept			json
//	@Produce		json
//	@Param			request	body		privateFeedbackAskRequestBody	true	"who and about what"
//	@Success		200		{object}	http.standardJsonResponse{}
//	@Failure		400		{object}	http.standardJsonResponse{}
//	@Failure		404		{object}	http.standardJsonResponse{}
//	@Failure		500		{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/requests [post]
func (s *Service) handlePrivateFeedbackAsk() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := privateFeedbackAskRequestBody{}
		if !s.privateFeedbackBody(w, r, &body) {
			return
		}

		err := s.PrivateFeedbackDataSvc.PrivateFeedbackRequestCreate(r.Context(), web.SessionUserID(r), body.UserIDs, body.Message,
			body.AboutID, body.OrganizationID)
		if err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackAsk", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handlePrivateFeedbackRequestRemove cancels or declines a request
//
//	@Summary		Remove Private Feedback Request
//	@Description	cancels a request the signed in user made, or declines one made of them
//	@Tags			private-feedback
//	@Produce		json
//	@Param			requestId	path		string	true	"the request ID"
//	@Success		200			{object}	http.standardJsonResponse{}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/private-feedback/requests/{requestId} [delete]
func (s *Service) handlePrivateFeedbackRequestRemove() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := s.privateFeedbackID(w, r, "requestId")
		if !ok {
			return
		}

		if err := s.PrivateFeedbackDataSvc.PrivateFeedbackRequestRemove(r.Context(), web.SessionUserID(r), id); err != nil {
			s.privateFeedbackFailure(w, r, "handlePrivateFeedbackRequestRemove", err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

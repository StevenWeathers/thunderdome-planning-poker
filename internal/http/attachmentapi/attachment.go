// Package attachmentapi holds the REST handlers of the wiki pages, diagrams and sketchboards attached to sessions
package attachmentapi

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// DataSvc keeps what sessions have attached
type DataSvc interface {
	List(ctx context.Context, session thunderdome.AttachmentSession, viewer thunderdome.AttachmentViewer,
	) (*thunderdome.SessionAttachmentList, error)
	Targets(ctx context.Context, session thunderdome.AttachmentSession, viewer thunderdome.AttachmentViewer,
		search string) ([]*thunderdome.AttachmentTarget, error)
	Attach(ctx context.Context, session thunderdome.AttachmentSession, userID string,
		viewer thunderdome.AttachmentViewer, kind string, targetID string) error
	Detach(ctx context.Context, session thunderdome.AttachmentSession, attachmentID string) error
	Uses(ctx context.Context, viewer thunderdome.AttachmentViewer, kind string, targetID string,
	) ([]*thunderdome.AttachmentUse, error)
	// CanRead reports whether the user may open the session: they are in it, or it has no join code
	CanRead(ctx context.Context, session thunderdome.AttachmentSession, userID string) (bool, error)
}

// Service serves the handlers
type Service struct {
	Logger *otelzap.Logger
	Data   DataSvc
	// Kinds are those the instance has turned on
	Kinds []string
}

// Session is what the routes of one kind of session need
type Session struct {
	Type thunderdome.SessionType
	// IDParam names the path value of the session, and StoryParam that of its story, when attachments are on stories
	IDParam    string
	StoryParam string
	// ConfirmReader writes the failure and returns false for those who may not open the session, such as disabled
	// members
	ConfirmReader func(w http.ResponseWriter, r *http.Request, sessionID string) bool
	// ConfirmFacilitator returns an error unless the user facilitates the session
	ConfirmFacilitator func(sessionID string, userID string) error
	// Changed tells those in the session that its attachments have changed
	Changed func(sessionID string)
}

type attachBody struct {
	Kind string `json:"kind" validate:"required,oneof=wiki_page diagram sketchboard"`
	ID   string `json:"id" validate:"required,uuid"`
} //	@name	http.sessionAttachBody

// Guards let requests through to the routes of a session's attachments
type Guards struct {
	// SignedIn lets in the signed in, and Member of them only those taking part in the session
	SignedIn func(http.HandlerFunc) http.HandlerFunc
	Member   func(http.HandlerFunc) http.HandlerFunc
}

// RegisterRoutes adds the routes of a session's attachments below base
func (s *Service) RegisterRoutes(router *http.ServeMux, base string, guards Guards, session Session) {
	only := func(h http.HandlerFunc) http.HandlerFunc { return guards.SignedIn(guards.Member(h)) }
	s.RegisterListRoute(router, base, guards, session)
	router.Handle("GET "+base+"/attachments/targets", only(s.facilitator(session, s.handleTargets(session))))
	router.Handle("POST "+base+"/attachments", only(s.facilitator(session, s.handleAttach(session))))
	router.Handle("DELETE "+base+"/attachments/{attachmentId}",
		only(s.facilitator(session, s.handleDetach(session))))
}

// RegisterListRoute adds only the reading of what is listed, for what nothing is attached to but has pages linking it
func (s *Service) RegisterListRoute(router *http.ServeMux, base string, guards Guards, session Session) {
	// those watching, who aren't taking part, read them too
	router.Handle("GET "+base+"/attachments", guards.SignedIn(s.reader(session, s.handleList(session))))
}

// asked is the session of the request, which fails it when an ID isn't one
func (s *Service) asked(w http.ResponseWriter, r *http.Request, session Session,
) (thunderdome.AttachmentSession, bool) {
	asked := thunderdome.AttachmentSession{Type: session.Type}
	names := []string{session.IDParam}
	if session.StoryParam != "" {
		names = append(names, session.StoryParam)
	}
	ids, ok := web.PathIDs(w, r, names...)
	if !ok {
		return asked, false
	}
	asked.ID = ids[0]
	if session.StoryParam != "" {
		asked.StoryID = ids[1]
	}

	return asked, true
}

func (s *Service) viewer(r *http.Request) thunderdome.AttachmentViewer {
	return thunderdome.AttachmentViewer{UserID: web.ViewerID(r), Kinds: s.Kinds}
}

// reader lets through those who may open the session
func (s *Service) reader(session Session, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		if !session.ConfirmReader(w, r, asked.ID) {
			return
		}
		userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
		if userType != thunderdome.AdminUserType {
			allowed, err := s.Data.CanRead(r.Context(), asked, web.SessionUserID(r))
			if err != nil {
				s.failure(w, r, "confirm session reader", err)
				return
			}
			if !allowed {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_SESSION"))
				return
			}
		}

		h(w, r)
	}
}

// facilitator lets only the session's facilitators and global admins through
func (s *Service) facilitator(session Session, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := r.PathValue(session.IDParam)
		if err := validate.Var(sessionID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		userType, _ := r.Context().Value(web.ContextKeyUserType).(string)
		if userType != thunderdome.AdminUserType &&
			session.ConfirmFacilitator(sessionID, web.SessionUserID(r)) != nil {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_FACILITATOR"))
			return
		}

		h(w, r)
	}
}

func (s *Service) failure(w http.ResponseWriter, r *http.Request, action string, err error) {
	switch {
	case errors.Is(err, thunderdome.ErrSessionAttachmentNotFound),
		errors.Is(err, thunderdome.ErrSessionAttachmentTarget):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrSessionAttachmentLimit):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("path", r.URL.Path),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// handleList gets what is attached to a session
//
//	@Summary		Get Session Attachments
//	@Description	the wiki pages, diagrams and sketchboards attached that the user can open, and how many they can't.
//	@Description	Those without an ID can't be detached: wiki pages that link to the session, and for a story what is on
//	@Description	its work item. A game as a whole lists only the wiki pages that link to it.
//	@Tags			attachment
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.SessionAttachmentList}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/attachments [get]
//	@Router			/storyboards/{storyboardId}/attachments [get]
//	@Router			/battles/{battleId}/plans/{planId}/attachments [get]
//	@Router			/battles/{battleId}/attachments [get]
func (s *Service) handleList(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		list, err := s.Data.List(r.Context(), asked, s.viewer(r))
		if err != nil {
			s.failure(w, r, "get session attachments", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleTargets searches what can be attached to a session
//
//	@Summary		Search Session Attachment Targets
//	@Description	for facilitators, what they can open and could attach, those of the session's team and projects first
//	@Tags			attachment
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Param			search			query	string	false	"words of the title"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.AttachmentTarget}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/attachments/targets [get]
//	@Router			/storyboards/{storyboardId}/attachments/targets [get]
//	@Router			/battles/{battleId}/plans/{planId}/attachments/targets [get]
func (s *Service) handleTargets(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		search := []rune(r.URL.Query().Get("search"))
		targets, err := s.Data.Targets(r.Context(), asked, s.viewer(r), string(search[:min(len(search), thunderdome.AttachmentSearchMax)]))
		if err != nil {
			s.failure(w, r, "search session attachment targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleAttach attaches something to a session
//
//	@Summary		Attach To Session
//	@Description	for facilitators, attaches a wiki page, diagram or sketchboard they can open. It grants no access.
//	@Description	Returns what is now attached.
//	@Tags			attachment
//	@Accept			json
//	@Produce		json
//	@Param			retroId			path	string		false	"the retro ID"
//	@Param			storyboardId	path	string		false	"the storyboard ID"
//	@Param			battleId		path	string		false	"the Planning Poker game ID"
//	@Param			planId			path	string		false	"the story ID"
//	@Param			attachment		body	attachBody	true	"what to attach"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.SessionAttachmentList}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/attachments [post]
//	@Router			/storyboards/{storyboardId}/attachments [post]
//	@Router			/battles/{battleId}/plans/{planId}/attachments [post]
func (s *Service) handleAttach(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		var body attachBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		viewer := s.viewer(r)
		if !slices.Contains(viewer.Kinds, body.Kind) {
			s.failure(w, r, "attach to session", thunderdome.ErrSessionAttachmentTarget)
			return
		}
		err := s.Data.Attach(r.Context(), asked, web.SessionUserID(r), viewer, body.Kind, body.ID)
		if err != nil {
			s.failure(w, r, "attach to session", err)
			return
		}
		session.Changed(asked.ID)

		list, err := s.Data.List(r.Context(), asked, viewer)
		if err != nil {
			s.failure(w, r, "get session attachments", err)
			return
		}
		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleDetach takes an attachment off a session
//
//	@Summary		Detach From Session
//	@Description	for facilitators, takes an attachment off. What was attached stays as it is.
//	@Tags			attachment
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Param			attachmentId	path	string	true	"the attachment ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/attachments/{attachmentId} [delete]
//	@Router			/storyboards/{storyboardId}/attachments/{attachmentId} [delete]
//	@Router			/battles/{battleId}/plans/{planId}/attachments/{attachmentId} [delete]
func (s *Service) handleDetach(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "attachmentId")
		if !ok {
			return
		}
		if err := s.Data.Detach(r.Context(), asked, ids[0]); err != nil {
			s.failure(w, r, "detach from session", err)
			return
		}
		session.Changed(asked.ID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

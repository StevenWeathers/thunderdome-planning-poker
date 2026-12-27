// Package sessionlinkapi holds the REST handlers of the wiki pages, diagrams and sketchboards linked to sessions
package sessionlinkapi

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

// DataSvc keeps what sessions have linked
type DataSvc interface {
	List(ctx context.Context, session thunderdome.LinkSession, viewer thunderdome.SessionLinkViewer,
	) (*thunderdome.SessionLinkList, error)
	Targets(ctx context.Context, session thunderdome.LinkSession, viewer thunderdome.SessionLinkViewer,
		search string) ([]*thunderdome.SessionLinkTarget, error)
	Link(ctx context.Context, session thunderdome.LinkSession, userID string,
		viewer thunderdome.SessionLinkViewer, kind string, targetID string) error
	Unlink(ctx context.Context, session thunderdome.LinkSession, linkID string) error
	Uses(ctx context.Context, viewer thunderdome.SessionLinkViewer, kind string, targetID string,
	) ([]*thunderdome.SessionLinkUse, error)
	// CanRead reports whether the user may open the session: they are in it, or it has no join code
	CanRead(ctx context.Context, session thunderdome.LinkSession, userID string) (bool, error)
	// StoryCounts gets how many links each story of a storyboard lists to the viewer, by the story's ID
	StoryCounts(ctx context.Context, storyboardID string, userID string, viewer thunderdome.SessionLinkViewer,
	) (map[string]int, error)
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
	// IDParam names the path value of the session, and StoryParam that of its story, when links are on stories
	IDParam    string
	StoryParam string
	// ConfirmReader writes the failure and returns false for those who may not open the session, such as disabled
	// members
	ConfirmReader func(w http.ResponseWriter, r *http.Request, sessionID string) bool
	// ConfirmFacilitator returns an error unless the user facilitates the session
	ConfirmFacilitator func(sessionID string, userID string) error
	// ConfirmEditor, when set, decides who links and unlinks in place of facilitation. It writes the failure and
	// returns false for those who may not.
	ConfirmEditor func(w http.ResponseWriter, r *http.Request, sessionID string) bool
	// ConfirmStory, when set, writes the failure and returns false for a story that is kept from the user
	ConfirmStory func(w http.ResponseWriter, r *http.Request, asked thunderdome.LinkSession) bool
	// Changed tells those in the session that its links have changed
	Changed func(sessionID string)
}

type linkBody struct {
	Kind string `json:"kind" validate:"required,oneof=wiki_page diagram sketchboard"`
	ID   string `json:"id" validate:"required,uuid"`
} //	@name	http.sessionLinkBody

// Guards let requests through to the routes of a session's links
type Guards struct {
	// SignedIn lets in the signed in, and Member of them only those taking part in the session
	SignedIn func(http.HandlerFunc) http.HandlerFunc
	Member   func(http.HandlerFunc) http.HandlerFunc
}

// RegisterRoutes adds the routes of a session's links below base
func (s *Service) RegisterRoutes(router *http.ServeMux, base string, guards Guards, session Session) {
	only := func(h http.HandlerFunc) http.HandlerFunc { return guards.SignedIn(guards.Member(h)) }
	s.RegisterListRoute(router, base, guards, session)
	manage := func(h http.HandlerFunc) http.HandlerFunc {
		if session.ConfirmEditor != nil {
			return only(s.editorOnly(session, s.shownStoryOnly(session, h)))
		}

		return only(s.facilitator(session, s.shownStoryOnly(session, h)))
	}
	router.Handle("GET "+base+"/links/targets", manage(s.handleTargets(session)))
	router.Handle("POST "+base+"/links", manage(s.handleLink(session)))
	router.Handle("DELETE "+base+"/links/{linkId}", manage(s.handleUnlink(session)))
}

// RegisterStoryCountsRoute adds the route of how many links each story of a storyboard has
func (s *Service) RegisterStoryCountsRoute(router *http.ServeMux, base string, guards Guards, session Session) {
	router.Handle("GET "+base+"/story-link-counts",
		guards.SignedIn(s.reader(session, s.handleStoryCounts(session))))
}

// editorOnly lets only those who may edit through
func (s *Service) editorOnly(session Session, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok || !session.ConfirmEditor(w, r, asked.ID) {
			return
		}

		h(w, r)
	}
}

// shownStoryOnly turns away requests for a story that is kept from the user
func (s *Service) shownStoryOnly(session Session, h http.HandlerFunc) http.HandlerFunc {
	if session.ConfirmStory == nil {
		return h
	}

	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok || !session.ConfirmStory(w, r, asked) {
			return
		}

		h(w, r)
	}
}

// RegisterListRoute adds only the reading of what is listed, for what nothing is linked to but has pages linking it
func (s *Service) RegisterListRoute(router *http.ServeMux, base string, guards Guards, session Session) {
	// those watching, who aren't taking part, read them too
	router.Handle("GET "+base+"/links",
		guards.SignedIn(s.reader(session, s.shownStoryOnly(session, s.handleList(session)))))
}

// asked is the session of the request, which fails it when an ID isn't one
func (s *Service) asked(w http.ResponseWriter, r *http.Request, session Session,
) (thunderdome.LinkSession, bool) {
	asked := thunderdome.LinkSession{Type: session.Type}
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

func (s *Service) viewer(r *http.Request) thunderdome.SessionLinkViewer {
	return thunderdome.SessionLinkViewer{UserID: web.ViewerID(r), Kinds: s.Kinds}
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
	case errors.Is(err, thunderdome.ErrSessionLinkNotFound),
		errors.Is(err, thunderdome.ErrSessionLinkTarget):
		web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
	case errors.Is(err, thunderdome.ErrSessionLinkLimit):
		web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
	default:
		s.Logger.Ctx(r.Context()).Error(action+" error", zap.Error(err), zap.String("path", r.URL.Path),
			zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
	}
}

// handleList gets what is linked to a session
//
//	@Summary		Get Session Links
//	@Description	the wiki pages, diagrams and sketchboards linked that the user can open, and how many they can't.
//	@Description	Those without an ID can't be removed: wiki pages that link to the session, and for a story what is on
//	@Description	its work item. A game as a whole lists only the wiki pages that link to it, and a storyboard as a
//	@Description	whole not what is linked to its stories.
//	@Tags			session-link
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Param			storyId			path	string	false	"the storyboard story ID"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.SessionLinkList}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/links [get]
//	@Router			/storyboards/{storyboardId}/links [get]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/links [get]
//	@Router			/battles/{battleId}/plans/{planId}/links [get]
//	@Router			/battles/{battleId}/links [get]
func (s *Service) handleList(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		list, err := s.Data.List(r.Context(), asked, s.viewer(r))
		if err != nil {
			s.failure(w, r, "get session links", err)
			return
		}

		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleTargets searches what can be linked to a session
//
//	@Summary		Search Session Link Targets
//	@Description	for facilitators, or for a storyboard story those who may edit it, what they can open and could
//	@Description	link, those of the session's team and projects first
//	@Tags			session-link
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Param			storyId			path	string	false	"the storyboard story ID"
//	@Param			search			query	string	false	"words of the title"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.SessionLinkTarget}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/links/targets [get]
//	@Router			/storyboards/{storyboardId}/links/targets [get]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/links/targets [get]
//	@Router			/battles/{battleId}/plans/{planId}/links/targets [get]
func (s *Service) handleTargets(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		search := []rune(r.URL.Query().Get("search"))
		targets, err := s.Data.Targets(r.Context(), asked, s.viewer(r), string(search[:min(len(search), thunderdome.SessionLinkSearchMax)]))
		if err != nil {
			s.failure(w, r, "search session link targets", err)
			return
		}

		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleLink links something to a session
//
//	@Summary		Link To Session
//	@Description	for facilitators, or for a storyboard story those who may edit it, links a wiki page, diagram or
//	@Description	sketchboard they can open. It grants no access. Returns what is now linked.
//	@Tags			session-link
//	@Accept			json
//	@Produce		json
//	@Param			retroId			path	string		false	"the retro ID"
//	@Param			storyboardId	path	string		false	"the storyboard ID"
//	@Param			battleId		path	string		false	"the Planning Poker game ID"
//	@Param			planId			path	string		false	"the story ID"
//	@Param			storyId			path	string		false	"the storyboard story ID"
//	@Param			link			body	linkBody	true	"what to link"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.SessionLinkList}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Failure		409				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/links [post]
//	@Router			/storyboards/{storyboardId}/links [post]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/links [post]
//	@Router			/battles/{battleId}/plans/{planId}/links [post]
func (s *Service) handleLink(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		var body linkBody
		if !web.DecodeValid(w, r, &body) {
			return
		}
		viewer := s.viewer(r)
		if !slices.Contains(viewer.Kinds, body.Kind) {
			s.failure(w, r, "link to session", thunderdome.ErrSessionLinkTarget)
			return
		}
		err := s.Data.Link(r.Context(), asked, web.SessionUserID(r), viewer, body.Kind, body.ID)
		if err != nil {
			s.failure(w, r, "link to session", err)
			return
		}
		session.Changed(asked.ID)

		list, err := s.Data.List(r.Context(), asked, viewer)
		if err != nil {
			s.failure(w, r, "get session links", err)
			return
		}
		web.Success(w, http.StatusOK, list, nil)
	}
}

// handleUnlink takes a link off a session
//
//	@Summary		Remove Session Link
//	@Description	for facilitators, or for a storyboard story those who may edit it, removes a link. What was
//	@Description	linked stays as it is.
//	@Tags			session-link
//	@Produce		json
//	@Param			retroId			path	string	false	"the retro ID"
//	@Param			storyboardId	path	string	false	"the storyboard ID"
//	@Param			battleId		path	string	false	"the Planning Poker game ID"
//	@Param			planId			path	string	false	"the story ID"
//	@Param			storyId			path	string	false	"the storyboard story ID"
//	@Param			linkId			path	string	true	"the link ID"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/retros/{retroId}/links/{linkId} [delete]
//	@Router			/storyboards/{storyboardId}/links/{linkId} [delete]
//	@Router			/storyboards/{storyboardId}/stories/{storyId}/links/{linkId} [delete]
//	@Router			/battles/{battleId}/plans/{planId}/links/{linkId} [delete]
func (s *Service) handleUnlink(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		ids, ok := web.PathIDs(w, r, "linkId")
		if !ok {
			return
		}
		if err := s.Data.Unlink(r.Context(), asked, ids[0]); err != nil {
			s.failure(w, r, "unlink from session", err)
			return
		}
		session.Changed(asked.ID)

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleStoryCounts gets how many links each story of a storyboard has
//
//	@Summary		Get Storyboard Story Link Counts
//	@Description	how many wiki pages, diagrams and sketchboards each story lists, those the user can't open
//	@Description	included, by the story's ID. Stories without any, and those hidden from the user, are left out.
//	@Tags			session-link
//	@Produce		json
//	@Param			storyboardId	path	string	true	"the storyboard ID"
//	@Success		200				object	http.standardJsonResponse{data=map[string]int}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		403				object	http.standardJsonResponse{}
//	@Failure		404				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/storyboards/{storyboardId}/story-link-counts [get]
func (s *Service) handleStoryCounts(session Session) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		asked, ok := s.asked(w, r, session)
		if !ok {
			return
		}
		counts, err := s.Data.StoryCounts(r.Context(), asked.ID, web.SessionUserID(r), s.viewer(r))
		if err != nil {
			s.failure(w, r, "count story links", err)
			return
		}

		web.Success(w, http.StatusOK, counts, nil)
	}
}

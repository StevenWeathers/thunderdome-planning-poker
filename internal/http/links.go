package http

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sessionlinkapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// linkAPI serves what is linked to sessions, of the kinds the instance has turned on
func (s *Service) linkAPI() *sessionlinkapi.Service {
	kinds := make([]string, 0, len(thunderdome.SessionLinkKinds))
	for _, kind := range []struct {
		name    string
		enabled bool
	}{
		{thunderdome.SessionLinkWikiPage, s.Config.FeatureWiki},
		{thunderdome.SessionLinkDiagram, s.Config.FeatureDiagram},
		{thunderdome.SessionLinkSketchboard, s.Config.FeatureSketchboard},
	} {
		if kind.enabled {
			kinds = append(kinds, kind.name)
		}
	}

	return &sessionlinkapi.Service{Logger: s.Logger, Data: s.SessionLinkDataSvc, Kinds: kinds}
}

// registerLinkUses adds the listing of the sessions something is linked to
func (s *Service) registerLinkUses(router *http.ServeMux, prefix string) {
	sessions := make([]thunderdome.SessionType, 0, 3)
	for _, session := range []struct {
		of      thunderdome.SessionType
		enabled bool
	}{
		{thunderdome.SessionTypeRetro, s.Config.FeatureRetro},
		{thunderdome.SessionTypeStoryboard, s.Config.FeatureStoryboard},
		{thunderdome.SessionTypePoker, s.Config.FeaturePoker},
	} {
		if session.enabled {
			sessions = append(sessions, session.of)
		}
	}
	s.linkAPI().RegisterUsesRoute(router, prefix, s.guard().UserOnly, sessions)
}

// linkGuards let requests through to a session's links, member being the check of taking part in it
func (s *Service) linkGuards(member func(http.HandlerFunc) http.HandlerFunc) sessionlinkapi.Guards {
	return sessionlinkapi.Guards{SignedIn: s.guard().UserOnly, Member: member}
}

// confirmStoryEditor turns away those who may not edit a storyboard's stories: those who may only watch it, and
// while its facilitators have paused editing, everyone but them and global admins
func (s *Service) confirmStoryEditor(w http.ResponseWriter, r *http.Request, storyboardID string) bool {
	if !s.guard().ConfirmSessionEditor(w, r, thunderdome.SessionTypeStoryboard, storyboardID) {
		return false
	}
	if userType, _ := r.Context().Value(web.ContextKeyUserType).(string); userType == thunderdome.AdminUserType {
		return true
	}

	workshop, err := s.StoryboardDataSvc.GetStoryboardWorkshop(r.Context(), storyboardID, "")
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("confirm story editor error", zap.Error(err),
			zap.String("storyboard_id", storyboardID), zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
		return false
	}
	if workshop.EditingPaused &&
		s.StoryboardDataSvc.ConfirmStoryboardFacilitator(storyboardID, web.SessionUserID(r)) != nil {
		web.Failure(w, http.StatusForbidden,
			web.Errorf(web.EUNAUTHORIZED, thunderdome.ErrStoryboardEditingPaused.Error()))
		return false
	}

	return true
}

// confirmStoryShown answers as though there were no story when a brainstorm hides it from the user
func (s *Service) confirmStoryShown(w http.ResponseWriter, r *http.Request, asked thunderdome.LinkSession) bool {
	hidden, err := s.StoryboardDataSvc.StoryHiddenFrom(r.Context(), asked.ID, asked.StoryID, web.SessionUserID(r))
	if err != nil {
		s.Logger.Ctx(r.Context()).Error("confirm story shown error", zap.Error(err),
			zap.String("storyboard_id", asked.ID), zap.String("session_user_id", web.SessionUserID(r)))
		web.Failure(w, http.StatusInternalServerError, err)
		return false
	}
	if hidden {
		web.Failure(w, http.StatusNotFound,
			web.Errorf(web.ENOTFOUND, thunderdome.ErrStoryboardStoryNotFound.Error()))
		return false
	}

	return true
}

// linkReader turns away those who may not open a session of the type at all
func (s *Service) linkReader(sessionType thunderdome.SessionType,
) func(http.ResponseWriter, *http.Request, string) bool {
	return func(w http.ResponseWriter, r *http.Request, sessionID string) bool {
		return s.guard().ConfirmSessionReader(w, r, sessionType, sessionID)
	}
}

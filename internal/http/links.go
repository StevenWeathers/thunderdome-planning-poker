package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/sessionlinkapi"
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

// linkReader turns away those who may not open a session of the type at all
func (s *Service) linkReader(sessionType thunderdome.SessionType,
) func(http.ResponseWriter, *http.Request, string) bool {
	return func(w http.ResponseWriter, r *http.Request, sessionID string) bool {
		return s.guard().ConfirmSessionReader(w, r, sessionType, sessionID)
	}
}

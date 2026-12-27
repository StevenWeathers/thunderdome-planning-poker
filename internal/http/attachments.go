package http

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/attachmentapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// attachmentAPI serves what is attached to sessions, of the kinds the instance has turned on
func (s *Service) attachmentAPI() *attachmentapi.Service {
	kinds := make([]string, 0, len(thunderdome.AttachmentKinds))
	for _, kind := range []struct {
		name    string
		enabled bool
	}{
		{thunderdome.AttachmentWikiPage, s.Config.FeatureWiki},
		{thunderdome.AttachmentDiagram, s.Config.FeatureDiagram},
		{thunderdome.AttachmentSketchboard, s.Config.FeatureSketchboard},
	} {
		if kind.enabled {
			kinds = append(kinds, kind.name)
		}
	}

	return &attachmentapi.Service{Logger: s.Logger, Data: s.AttachmentDataSvc, Kinds: kinds}
}

// registerAttachmentUses adds the listing of the sessions something is attached to
func (s *Service) registerAttachmentUses(router *http.ServeMux, prefix string) {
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
	s.attachmentAPI().RegisterUsesRoute(router, prefix, s.guard().UserOnly, sessions)
}

// attachmentGuards let requests through to a session's attachments, member being the check of taking part in it
func (s *Service) attachmentGuards(member func(http.HandlerFunc) http.HandlerFunc) attachmentapi.Guards {
	return attachmentapi.Guards{SignedIn: s.guard().UserOnly, Member: member}
}

// attachmentReader turns away those who may not open a session of the type at all
func (s *Service) attachmentReader(sessionType thunderdome.SessionType,
) func(http.ResponseWriter, *http.Request, string) bool {
	return func(w http.ResponseWriter, r *http.Request, sessionID string) bool {
		return s.guard().ConfirmSessionReader(w, r, sessionType, sessionID)
	}
}

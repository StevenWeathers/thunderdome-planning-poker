package sketchboardapi

import (
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var sketchboardLinkKinds = []string{
	thunderdome.SketchboardLinkWorkItem, thunderdome.SketchboardLinkService, thunderdome.SketchboardLinkDiagram,
	thunderdome.SketchboardLinkBoard,
}

// viewer is who is asking, or nothing for a global admin, who can open everything
func viewer(r *http.Request) string {
	if access.IsGlobalAdmin(r) {
		return ""
	}

	return userID(r)
}

// handleLinkTargets finds what an element can link to
//
//	@Summary		Get Sketchboard Link Targets
//	@Description	find the work items, services, diagrams or sketchboards of the board's owner, or of the projects under
//	@Description	it, that the person asking can open, for an element to link to
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Param			kind			query		string	true	"what to find"	Enums(workItem, service, diagram, sketchboard)
//	@Param			q				query		string	false	"words of the name, or of a work item's key or title"
//	@Success		200				{object}	http.standardJsonResponse{data=[]thunderdome.SketchboardLinkTarget}
//	@Failure		400				{object}	http.standardJsonResponse{}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/sketchboards/{sketchboardId}/link-targets [get]
//	@Router			/teams/{teamId}/sketchboards/{sketchboardId}/link-targets [get]
//	@Router			/organizations/{orgId}/teams/{teamId}/sketchboards/{sketchboardId}/link-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/teams/{teamId}/sketchboards/{sketchboardId}/link-targets [get]
//	@Router			/organizations/{orgId}/departments/{departmentId}/sketchboards/{sketchboardId}/link-targets [get]
//	@Router			/organizations/{orgId}/sketchboards/{sketchboardId}/link-targets [get]
func (s *Service) handleLinkTargets(pathName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		owner, id, ok := scopeAndID(w, r, pathName)
		if !ok {
			return
		}
		kind, search := r.URL.Query().Get("kind"), strings.ToValidUTF8(r.URL.Query().Get("q"), "")
		if !slices.Contains(sketchboardLinkKinds, kind) || utf8.RuneCountInString(search) > 100 {
			s.failure(w, r, "validate sketchboard link search", thunderdome.ErrSketchboardInvalid)
			return
		}
		// there are no diagrams to link to where the instance is without them
		if s.WithoutDiagrams && kind == thunderdome.SketchboardLinkDiagram {
			web.Success(w, http.StatusOK, []*thunderdome.SketchboardLinkTarget{}, nil)
			return
		}
		targets, err := s.SketchboardDataSvc.SketchboardLinkTargets(r.Context(), owner, id, viewer(r), kind, search)
		if err != nil {
			s.failure(w, r, "list sketchboard link targets", err)
			return
		}
		web.Success(w, http.StatusOK, targets, nil)
	}
}

// handleLocation finds where a sketchboard now is
//
//	@Summary		Get Sketchboard Location
//	@Description	get where a sketchboard the person asking can open now is, by its ID alone
//	@Tags			sketchboard
//	@Produce		json
//	@Param			sketchboardId	path		string	true	"the sketchboard ID"
//	@Success		200				{object}	http.standardJsonResponse{data=thunderdome.SketchboardLocation}
//	@Failure		404				{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/sketchboards/{sketchboardId}/location [get]
func (s *Service) handleLocation() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "sketchboardId")
		if !ok {
			return
		}
		found, err := s.SketchboardDataSvc.FindSketchboard(r.Context(), ids[0], viewer(r))
		if err != nil {
			s.failure(w, r, "find sketchboard", err)
			return
		}
		web.Success(w, http.StatusOK, found, nil)
	}
}

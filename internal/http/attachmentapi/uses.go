package attachmentapi

import (
	"net/http"
	"slices"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// RegisterUsesRoute adds the route of the sessions something is attached to, of the types the instance has turned on
func (s *Service) RegisterUsesRoute(router *http.ServeMux, prefix string,
	signedIn func(http.HandlerFunc) http.HandlerFunc, sessions []thunderdome.SessionType,
) {
	router.Handle("GET "+prefix+"/api/attachables/{kind}/{targetId}/sessions", signedIn(s.handleUses(sessions)))
}

// handleUses lists the sessions something is attached to
//
//	@Summary		Get Sessions Using An Attachment
//	@Description	the retros, storyboards and Planning Poker stories that a wiki page, diagram or sketchboard the user
//	@Description	can open is attached to, of those the user has joined, is on the team of, or administers above.
//	@Description	Others are left out without a count.
//	@Tags			attachment
//	@Produce		json
//	@Param			kind		path	string	true	"what it is"	Enums(wiki_page, diagram, sketchboard)
//	@Param			targetId	path	string	true	"the wiki page, diagram or sketchboard ID"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.AttachmentUse}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/attachables/{kind}/{targetId}/sessions [get]
func (s *Service) handleUses(sessions []thunderdome.SessionType) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind := r.PathValue("kind")
		if err := validate.Var(kind, "oneof=wiki_page diagram sketchboard"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		ids, ok := web.PathIDs(w, r, "targetId")
		if !ok {
			return
		}
		uses, err := s.Data.Uses(r.Context(), s.viewer(r), kind, ids[0])
		if err != nil {
			s.failure(w, r, "get attachment uses", err)
			return
		}
		uses = slices.DeleteFunc(uses, func(use *thunderdome.AttachmentUse) bool {
			return !slices.Contains(sessions, use.Type)
		})

		web.Success(w, http.StatusOK, uses, nil)
	}
}

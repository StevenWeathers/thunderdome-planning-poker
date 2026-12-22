package workitems

import (
	"net/http"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleSetItemPitch changes what a pitch has beside its description
//
//	@Summary		Set Item Pitch
//	@Description	changes the solution, rabbit holes, no-gos, appetite or state of a pitch, leaving alone what is left
//	@Description	out. Its problem is the item's description. The appetite is small, big or empty, and the state shaping or
//	@Description	ready, or notBet for a ready one that is passed over. Ready needs a problem and an appetite, and clearing either
//	@Description	returns a ready pitch to shaping. A pitch
//	@Description	in a sprint is bet: its state can't be changed and its appetite and problem can't be cleared. The project
//	@Description	must have pitches turned on. Any project member may.
//	@Tags			workItem
//	@Accept			json
//	@Produce		json
//	@Param			projectId	path		string						true	"the project ID"
//	@Param			itemId		path		string						true	"the item ID"
//	@Param			pitch		body		thunderdome.ItemPitchPatch	true	"what to change"
//	@Success		200			{object}	http.standardJsonResponse{data=thunderdome.Item}
//	@Failure		400			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		409			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/projects/{projectId}/items/{itemId}/pitch [put]
func (s *Service) handleSetItemPitch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ids, ok := web.PathIDs(w, r, "projectId", "itemId")
		if !ok {
			return
		}
		var patch thunderdome.ItemPitchPatch
		if !web.DecodeBody(w, r, &patch) {
			return
		}

		userID, _ := r.Context().Value(web.ContextKeyUserID).(string)
		item, err := s.WorkItemDataSvc.SetItemPitch(r.Context(), ids[0], ids[1], userID, patch)
		if err != nil {
			s.failures().WorkItem(w, r, "set item pitch", err)
			return
		}

		web.Success(w, http.StatusOK, item, nil)
	}
}

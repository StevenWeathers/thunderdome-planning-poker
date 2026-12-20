package pokerapi

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleGetPokerImage serves an image copied into a game's story
//
//	@Summary		Get Planning Poker Story Image
//	@Description	get an image copied into one of the game's stories, for those who can open the game
//	@Tags			poker
//	@Produce		png,jpeg,gif
//	@Param			battleId	path		string	true	"the Planning Poker game ID"
//	@Param			imageId		path		string	true	"the image ID"
//	@Success		200			{file}		file
//	@Failure		403			{object}	http.standardJsonResponse{}
//	@Failure		404			{object}	http.standardJsonResponse{}
//	@Failure		500			{object}	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/battles/{battleId}/images/{imageId} [get]
func (s *Service) handleGetPokerImage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := web.PathIDs(w, r, "battleId", "imageId"); !ok {
			return
		}
		ctx := r.Context()
		gameID := r.PathValue("battleId")
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string)
		userType, _ := ctx.Value(web.ContextKeyUserType).(string)

		if !s.Guard.ConfirmSessionReader(w, r, thunderdome.SessionTypePoker, gameID) {
			return
		}

		// whoever can read the game can read its images, which are part of what it shows
		game, err := s.PokerDataSvc.GetGameByID(gameID, sessionUserID)
		if err != nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "BATTLE_NOT_FOUND"))
			return
		}
		if game.JoinCode != "" {
			userErr := s.PokerDataSvc.GetUserActiveStatus(gameID, sessionUserID)
			if userErr != nil && userErr.Error() != "DUPLICATE_BATTLE_USER" && userType != thunderdome.AdminUserType {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "USER_MUST_JOIN_BATTLE"))
				return
			}
		}

		image, err := s.PokerDataSvc.GetImportedImage(ctx, gameID, r.PathValue("imageId"))
		if errors.Is(err, thunderdome.ErrImageNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, thunderdome.ErrImageNotFound.Error()))
			return
		} else if err != nil {
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(web.ImageTransferTimeout))
		w.Header().Set("Content-Type", image.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(len(image.Data)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// only the viewer's browser may keep it, and not for so long that lost access goes unnoticed
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(image.Data)
	}
}

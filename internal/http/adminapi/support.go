package adminapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

type supportTicketAdminReplyRequestBody struct {
	Body string `json:"body" validate:"required,max=2500" maxLength:"2500"`
} //	@name	http.supportTicketAdminReplyRequestBody

// handleSupportTicketReply adds an admin's reply to a support ticket
//
//	@Summary		Admin Reply to Support Ticket
//	@Description	Adds an admin's reply to a support ticket, which its submitter can read
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			ticketId	path	string								true	"The support ticket ID"
//	@Param			reply		body	supportTicketAdminReplyRequestBody	true	"the reply"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.AdminSupportTicketMessage}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/support-tickets/{ticketId}/replies [post]
func (s *Service) handleSupportTicketReply() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		ticketID := r.PathValue("ticketId")
		if err := validate.Var(ticketID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		var reply supportTicketAdminReplyRequestBody
		if err := json.NewDecoder(r.Body).Decode(&reply); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		reply.Body = strings.TrimSpace(reply.Body)
		if err := validate.Struct(reply); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		message, err := s.AdminDataSvc.ReplyToSupportTicket(ctx, ticketID, sessionUserID, reply.Body)
		switch {
		case errors.Is(err, thunderdome.ErrSupportTicketNotFound):
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		case errors.Is(err, thunderdome.ErrSupportTicketNoSubmitter):
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
		case err != nil:
			s.Logger.Ctx(ctx).Error("handleSupportTicketReply error", zap.Error(err), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
		default:
			web.Success(w, http.StatusOK, message, nil)
		}
	}
}

package userapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleUserSupportTickets lists the user's own support tickets
//
//	@Summary		List User Support Tickets
//	@Description	Lists the support tickets the user submitted, newest first
//	@Tags			user
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.UserSupportTicket,meta=http.pagination}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		403		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/support-tickets [get]
func (s *Service) handleUserSupportTickets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		tickets, count, err := s.UserDataSvc.ListUserSupportTickets(ctx, userID, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserSupportTickets error", zap.Error(err), zap.String("user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, tickets, &web.Pagination{Count: count, Offset: offset, Limit: limit})
	}
}

// handleUserSupportTicket gets one of the user's own support tickets
//
//	@Summary		Get User Support Ticket
//	@Description	Gets a support ticket the user submitted
//	@Tags			user
//	@Produce		json
//	@Param			userId		path	string	true	"the user ID"
//	@Param			ticketId	path	string	true	"the support ticket ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.UserSupportTicket}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/support-tickets/{ticketId} [get]
func (s *Service) handleUserSupportTicket() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ticketID, ok := supportTicketPath(w, r)
		if !ok {
			return
		}

		ticket, err := s.UserDataSvc.GetUserSupportTicket(ctx, userID, ticketID)
		if errors.Is(err, thunderdome.ErrSupportTicketNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserSupportTicket error", zap.Error(err),
				zap.String("user_id", userID), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, ticket, nil)
	}
}

type supportTicketReplyRequestBody struct {
	Body string `json:"body" validate:"required,max=2500" maxLength:"2500"`
} //	@name	http.supportTicketReplyRequestBody

// the most replies a submitter can send in the window, as each one notifies and emails admins
const (
	supportReplyLimit       = 10
	supportReplyLimitWindow = 10 * time.Minute
)

// handleUserSupportTicketReply adds the submitter's reply to their support ticket
//
//	@Summary		Reply to Support Ticket
//	@Description	Adds the submitter's reply to their support ticket, reopening it when it was resolved
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Param			userId		path	string							true	"the user ID"
//	@Param			ticketId	path	string							true	"the support ticket ID"
//	@Param			reply		body	supportTicketReplyRequestBody	true	"the reply"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SupportTicketMessage}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		403			object	http.standardJsonResponse{}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		429			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/support-tickets/{ticketId}/replies [post]
func (s *Service) handleUserSupportTicketReply() http.HandlerFunc {
	limiter := ratelimit.New(supportReplyLimit, supportReplyLimitWindow)

	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ticketID, ok := supportTicketPath(w, r)
		if !ok {
			return
		}
		// an admin replies from the admin side, so that their reply isn't taken for the submitter's
		if sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(string); !strings.EqualFold(sessionUserID, userID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "INVALID_USER"))
			return
		}

		var reply supportTicketReplyRequestBody
		if err := json.NewDecoder(r.Body).Decode(&reply); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		reply.Body = strings.TrimSpace(reply.Body)
		if err := validate.Struct(reply); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if !limiter.Allow(userID, time.Now()) {
			web.Failure(w, http.StatusTooManyRequests, web.Errorf(web.EINVALID, "RATE_LIMITED"))
			return
		}

		message, err := s.UserDataSvc.ReplyToUserSupportTicket(ctx, userID, ticketID, reply.Body)
		if errors.Is(err, thunderdome.ErrSupportTicketNotFound) {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserSupportTicketReply error", zap.Error(err),
				zap.String("user_id", userID), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.notifySupportTicketReply(ctx, ticketID)

		web.Success(w, http.StatusOK, message, nil)
	}
}

// supportTicketPath reads the user and ticket of the path, answering the request when either isn't an ID
func supportTicketPath(w http.ResponseWriter, r *http.Request) (userID string, ticketID string, ok bool) {
	userID, ticketID = r.PathValue("userId"), r.PathValue("ticketId")
	for _, id := range []string{userID, ticketID} {
		if err := validate.Var(id, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return "", "", false
		}
	}

	return userID, ticketID, true
}

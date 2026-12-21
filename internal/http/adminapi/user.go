package adminapi

import (
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// handleAdminUserMemberships lists everything a user belongs to
//
//	@Summary		Get User Memberships
//	@Description	Lists the organizations, departments, teams and projects a user belongs to, including disabled memberships
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.AdminUserMemberships}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/memberships [get]
func (s *Service) handleAdminUserMemberships() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		memberships, err := s.AdminDataSvc.ListUserMemberships(ctx, userID)
		switch {
		case errors.Is(err, thunderdome.ErrUserNotFound):
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		case err != nil:
			s.Logger.Ctx(ctx).Error("handleAdminUserMemberships error", zap.Error(err),
				zap.String("entity_user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
		default:
			web.Success(w, http.StatusOK, memberships, nil)
		}
	}
}

// handleAdminUserSupportTickets lists a user's support tickets
//
//	@Summary		Get User Support Tickets
//	@Description	Lists a user's support tickets, newest first
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.AdminUserSupportTicket,meta=web.Pagination}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		404		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/support-tickets [get]
func (s *Service) handleAdminUserSupportTickets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		if err := validate.Var(userID, "required,uuid"); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		limit, offset := web.LimitOffset(r)

		tickets, count, err := s.AdminDataSvc.ListUserSupportTickets(ctx, userID, limit, offset)
		switch {
		case errors.Is(err, thunderdome.ErrUserNotFound):
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, err.Error()))
		case err != nil:
			s.Logger.Ctx(ctx).Error("handleAdminUserSupportTickets error", zap.Error(err),
				zap.String("entity_user_id", userID))
			web.Failure(w, http.StatusInternalServerError, err)
		default:
			web.Success(w, http.StatusOK, tickets, &web.Pagination{Count: count, Limit: limit, Offset: offset})
		}
	}
}

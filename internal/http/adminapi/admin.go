package adminapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/authapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/registration"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"go.uber.org/zap"
)

// handleAppStats gets the applications stats
//
//	@Summary	Get Application Stats
//	@Deprecated
//	@Description	Get application stats such as count of registered users, plus aggregate counts of Projects, wiki, planning and integration features. Those feature counts are cached for a minute. Deprecated, use /admin/stats/overview and /admin/stats/{area}.
//	@Tags			admin
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=[]thunderdome.ApplicationStats}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/stats [get]
func (s *Service) handleAppStats() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		appStats, err := s.AdminDataSvc.GetAppStats(ctx)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleAppStats error", zap.Error(err), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, appStats, nil)
	}
}

// handleGetRegisteredUsers gets a list of registered users
//
//	@Summary		Get Registered Users
//	@Description	Get list of registered users, optionally searched and filtered
//	@Tags			admin
//	@Produce		json
//	@Param			search		query	string	false	"Part of a name or email, at least 3 characters"
//	@Param			disabled	query	bool	false	"Only disabled users when true, only enabled ones when false"
//	@Param			unverified	query	bool	false	"Only unverified users when true, only verified ones when false"
//	@Param			inactive	query	int		false	"Only users not active in this many days"	Enums(30, 90, 180, 365)
//	@Param			limit		query	int		false	"Max number of results to return"
//	@Param			offset		query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200			object	http.standardJsonResponse{data=[]thunderdome.User}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users [get]
func (s *Service) handleGetRegisteredUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)

		filter, err := userFilter(r)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, err)
			return
		}

		users, count, err := s.UserDataSvc.GetRegisteredUsers(ctx, filter, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetRegisteredUsers error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, users, meta)
	}
}

type userCreateRequestBody struct {
	Name      string `json:"name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password1 string `json:"password1" validate:"required,min=6,max=72"`
	Password2 string `json:"password2" validate:"required,min=6,max=72,eqfield=Password1"`
} //	@name	http.userCreateRequestBody

// HandleUserCreate registers a new authenticated user
//
//	@Summary		Create Registered User
//	@Description	Create a registered user
//	@Description	*Passwords are ignored and not required when magic link login is required
//	@Tags			admin
//	@Produce		json
//	@param			newUser	body	userCreateRequestBody	true	"new user object"
//	@Success		200		object	http.standardJsonResponse{data=thunderdome.User}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users [post]
func (s *Service) HandleUserCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		var user = userCreateRequestBody{}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &user)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		var accountErr error
		if s.Config.MagicLinkRequired {
			user.Password1, user.Password2 = "", ""
			accountErr = validate.StructExcept(user, "Password1", "Password2")
		} else {
			accountErr = validate.Struct(user)
		}

		if accountErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, accountErr.Error()))
			return
		}

		blocked, blockedErr := registration.GoogleAccountBlocksRegistration(ctx, s.Config.MagicLinkRequired, s.AuthDataSvc, user.Email)
		if blockedErr != nil {
			s.Logger.Ctx(ctx).Error("HandleUserCreate error", zap.Error(blockedErr))
			web.Failure(w, http.StatusInternalServerError, blockedErr)
			return
		}
		if blocked {
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, "ACCOUNT_EXISTS"))
			return
		}

		newUser, verifyID, err := s.UserDataSvc.CreateUser(ctx, user.Name, user.Email, user.Password1)
		if err != nil {
			s.Logger.Ctx(ctx).Error("HandleUserCreate error", zap.Error(err),
				zap.String("user_email", user.Email), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		err = s.Email.SendWelcome(user.Name, newUser.Email, verifyID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("HandleUserCreate error sending welcome email", zap.Error(err),
				zap.String("user_email", user.Email), zap.String("session_user_id", sessionUserID))
		}

		web.Success(w, http.StatusOK, newUser, nil)
	}
}

// handleUserPromote handles promoting a user to admin
//
//	@Summary		Promotes User
//	@Description	Promotes a user to admin
//	@Description	Grants read and write access to administrative information
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to promote"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/promote/ [patch]
func (s *Service) handleUserPromote() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.UserDataSvc.PromoteUser(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserPromote error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleUserDemote handles demoting a user to registered
//
//	@Summary		Demote User
//	@Description	Demotes a user from admin to registered
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to demote"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/demote [patch]
func (s *Service) handleUserDemote() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.UserDataSvc.DemoteUser(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserDemote error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleUserDisable handles disabling a user
//
//	@Summary		Disable User
//	@Description	Disable a user from logging in
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to disable"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/disable [patch]
func (s *Service) handleUserDisable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.UserDataSvc.DisableUser(ctx, userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserDisable error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		s.DisconnectUser(userID)
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleUserEnable handles enabling a user
//
//	@Summary		Enable User
//	@Description	Enable a user to allow login
//	@Tags			admin
//	@Produce		json
//	@Param			userId	path	string	true	"the user ID to enable"
//	@Success		200		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/enable [patch]
func (s *Service) handleUserEnable() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.UserDataSvc.EnableUser(r.Context(), userID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUserEnable error", zap.Error(err),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleAdminUpdateUserPassword sets a user's password and secures their account, as a password reset does
//
//	@Summary		Update Password
//	@Description	Sets the user's password. Like a password reset, it also ends all their sessions and removes their
//	@Description	passkeys and login links, so an account thought compromised is recovered.
//	@Tags			admin
//	@Param			userId		path	string								true	"the user ID to update password for"
//	@Param			passwords	body	authapi.UpdatePasswordRequestBody	false	"update password object"
//	@Success		200			object	http.standardJsonResponse{}
//	@Success		400			object	http.standardJsonResponse{}
//	@Success		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/users/{userId}/password [patch]
func (s *Service) handleAdminUpdateUserPassword() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := r.PathValue("userId")
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		idErr := validate.Var(userID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		var u = authapi.UpdatePasswordRequestBody{}
		jsonErr := json.Unmarshal(body, &u)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(u)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		userName, userEmail, updateErr := s.AuthDataSvc.UserRecoverPassword(ctx, userID, u.Password1)
		if updateErr != nil {
			s.Logger.Ctx(ctx).Error("handleAdminUpdateUserPassword error", zap.Error(updateErr),
				zap.String("entity_user_id", userID), zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, updateErr)
			return
		}
		s.DisconnectUser(userID)

		emailErr := s.Email.SendPasswordUpdate(userName, userEmail)
		if emailErr != nil {
			s.Logger.Ctx(ctx).Error("handleAdminUpdateUserPassword error sending password update email", zap.Error(emailErr),
				zap.String("user_email", web.SanitizeForLogs(userEmail)))
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetOrganizations gets a list of organizations
//
//	@Summary		Get Organizations
//	@Description	Get a list of organizations, optionally searched by name
//	@Tags			admin
//	@Produce		json
//	@Param			search	query	string	false	"Part of the name, at least 3 characters"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.Organization}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/organizations [get]
func (s *Service) handleGetOrganizations() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if !s.Config.OrganizationsEnabled {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "ORGANIZATIONS_DISABLED"))
			return
		}
		limit, offset := web.LimitOffset(r)

		search, err := optionalSearch(r)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, err)
			return
		}

		organizations, count, err := s.OrganizationDataSvc.OrganizationList(ctx, search, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetOrganizations error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, organizations, meta)
	}
}

// handleGetTeams gets a list of teams
//
//	@Summary		Get Teams
//	@Description	Get a list of teams that are outside of organizations and departments, or with scope=all every team
//	@Description	along with the names of its organization and department
//	@Tags			admin
//	@Produce		json
//	@Param			search	query	string	false	"Part of the team name, at least 3 characters"
//	@Param			scope	query	string	false	"all to include organization and department teams"	Enums(all)
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.AdminTeam}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/teams [get]
func (s *Service) handleGetTeams() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)

		search, err := optionalSearch(r)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, err)
			return
		}
		scope := r.URL.Query().Get("scope")
		if scope != "" && scope != "all" {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "scope must be all"))
			return
		}

		teams, count, err := s.TeamDataSvc.TeamList(ctx, search, scope == "all", limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetTeams error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, teams, meta)
	}
}

// handleGetAPIKeys gets a list of APIKeys
//
//	@Summary		Get API Keys
//	@Description	Get a list of users API Keys
//	@Tags			admin
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.UserAPIKey}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/apikeys [get]
func (s *Service) handleGetAPIKeys() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)

		teams := s.ApiKeyDataSvc.GetAPIKeys(ctx, limit, offset)

		web.Success(w, http.StatusOK, teams, nil)
	}
}

// handleSearchRegisteredUsersByEmail gets a list of registered users filtered by Email likeness
//
//	@Summary		Search Registered Users by Email
//	@Description	Get list of registered users filtered by Email likeness
//	@Tags			admin
//	@Produce		json
//	@Param			search	query	string	true	"The user Email to search for"
//	@Param			limit	query	int		false	"Max number of results to return"
//	@Param			offset	query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.User}
//	@Failure		400		object	http.standardJsonResponse{}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/search/users/email [get]
func (s *Service) handleSearchRegisteredUsersByEmail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		limit, offset := web.LimitOffset(r)
		search, err := web.SearchFromRequest(r)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, err)
			return
		}

		users, count, err := s.UserDataSvc.SearchRegisteredUsersByEmail(ctx, search, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSearchRegisteredUsersByEmail error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset), zap.String("user_email", search),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, users, meta)
	}
}

// handleListSupportTickets lists support tickets with pagination
//
//	@Summary		List Support Tickets
//	@Description	List support tickets with pagination
//	@Tags			admin
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.SupportTicket, meta=http.pagination}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/support-tickets [get]
func (s *Service) handleListSupportTickets() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)
		tickets, count, err := s.AdminDataSvc.ListSupportTickets(ctx, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleListSupportTickets error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, tickets, meta)
	}
}

// handleGetSupportTicketByID gets a support ticket by its ID
//
//	@Summary		Get Support Ticket by ID
//	@Description	Get a support ticket by its ID
//	@Tags			admin
//	@Produce		json
//	@Param			ticketId	path	string	true	"The support ticket ID"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SupportTicket}
//	@Failure		404			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/support-tickets/{ticketId} [get]
func (s *Service) handleGetSupportTicketByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ticketID := r.PathValue("ticketId")
		ticket, err := s.AdminDataSvc.GetSupportTicketByID(ctx, ticketID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetSupportTicketByID error", zap.Error(err), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if ticket == nil {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "Support ticket not found"))
			return
		}
		web.Success(w, http.StatusOK, ticket, nil)
	}
}

type supportTicketUpdateRequestBody struct {
	FullName       string  `json:"fullName" validate:"required"`
	Email          string  `json:"email" validate:"required,email"`
	Inquiry        string  `json:"inquiry" validate:"required"`
	AssignedTo     *string `json:"assignedTo,omitempty"`
	Notes          *string `json:"notes,omitempty"`
	MarkedResolved bool    `json:"markResolved,omitempty"`
	// Resolution is told to the submitter, left as it is when empty
	Resolution *string `json:"resolution,omitempty" validate:"omitempty,max=2500" maxLength:"2500"`
	// SeenAt is the updatedAt of the ticket as it was loaded. When given, resolving is refused if the submitter has
	// replied since
	SeenAt *time.Time `json:"seenAt,omitempty"`
} //	@name	http.supportTicketUpdateRequestBody

// handleUpdateSupportTicket updates a support ticket
//
//	@Summary		Update Support Ticket
//	@Description	Update a support ticket
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Param			ticketId	path	string							true	"The support ticket ID"
//	@Param			ticket		body	supportTicketUpdateRequestBody	true	"The support ticket object"
//	@Success		200			object	http.standardJsonResponse{data=thunderdome.SupportTicket}
//	@Failure		400			object	http.standardJsonResponse{}
//	@Failure		409			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/support-tickets/{ticketId} [put]
func (s *Service) handleUpdateSupportTicket() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ticketID := r.PathValue("ticketId")
		var ticket supportTicketUpdateRequestBody
		body, err := io.ReadAll(r.Body)
		if err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err := json.Unmarshal(body, &ticket); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if ticket.Resolution != nil {
			trimmed := strings.TrimSpace(*ticket.Resolution)
			ticket.Resolution = &trimmed
		}
		if err := validate.Struct(ticket); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		var resolvedAt *time.Time
		var resolvedBy *string
		if ticket.MarkedResolved {
			now := time.Now()
			resolvedAt = &now
			resolvedBy = &sessionUserID
		}

		// an unselected assignee is sent as an empty string
		if ticket.AssignedTo != nil && *ticket.AssignedTo == "" {
			ticket.AssignedTo = nil
		}

		// only a change of assignee is notified, not every update of an assigned ticket
		newAssignee := ""
		if ticket.AssignedTo != nil {
			previous, err := s.AdminDataSvc.GetSupportTicketByID(ctx, ticketID)
			if err != nil {
				s.Logger.Ctx(ctx).Error("handleUpdateSupportTicket error", zap.Error(err), zap.String("ticket_id", ticketID))
				web.Failure(w, http.StatusInternalServerError, err)
				return
			}
			if previous != nil &&
				(previous.AssignedTo == nil || !strings.EqualFold(*previous.AssignedTo, *ticket.AssignedTo)) {
				newAssignee = *ticket.AssignedTo
			}
		}

		// map to model
		ticketModel := thunderdome.SupportTicket{
			ID:         ticketID,
			UpdatedAt:  time.Now(),
			FullName:   ticket.FullName,
			Email:      ticket.Email,
			Inquiry:    ticket.Inquiry,
			AssignedTo: ticket.AssignedTo,
			Notes:      ticket.Notes,
			ResolvedAt: resolvedAt,
			ResolvedBy: resolvedBy,
			Resolution: ticket.Resolution,
			SeenAt:     ticket.SeenAt,
		}

		news, err := s.AdminDataSvc.UpdateSupportTicket(ctx, &ticketModel)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleUpdateSupportTicket error", zap.Error(err), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		if newAssignee != "" {
			s.notifySupportTicketAssigned(ctx, ticketID, newAssignee)
		}
		if news {
			s.notifySupportTicketSubmitter(ctx, ticketID, thunderdome.NotificationTypeSupportTicketResolved)
		}
		web.Success(w, http.StatusOK, ticket, nil)
	}
}

// handleDeleteSupportTicket deletes a support ticket by its ID
//
//	@Summary		Delete Support Ticket
//	@Description	Delete a support ticket by its ID
//	@Tags			admin
//	@Produce		json
//	@Param			ticketId	path	string	true	"The support ticket ID"
//	@Success		200			object	http.standardJsonResponse{}
//	@Failure		500			object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/support-tickets/{ticketId} [delete]
func (s *Service) handleDeleteSupportTicket() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ticketID := r.PathValue("ticketId")
		if err := s.AdminDataSvc.DeleteSupportTicket(ctx, ticketID); err != nil {
			s.Logger.Ctx(ctx).Error("handleDeleteSupportTicket error", zap.Error(err), zap.String("ticket_id", ticketID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}
		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleListAdminUsers
//
//	@Summary		List Admin Users
//	@Description	List admin users with pagination
//	@Tags			admin
//	@Produce		json
//	@Param			limit	query	int	false	"Max number of results to return"
//	@Param			offset	query	int	false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Success		200		object	http.standardJsonResponse{data=[]thunderdome.User, meta=http.pagination}
//	@Failure		500		object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/admin/admin-users [get]
func (s *Service) handleListAdminUsers() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		limit, offset := web.LimitOffset(r)

		adminUsers, count, err := s.AdminDataSvc.ListAdminUsers(ctx, limit, offset)
		if errors.Is(err, thunderdome.ErrSupportTicketChanged) {
			web.Failure(w, http.StatusConflict, web.Errorf(web.ECONFLICT, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleListAdminUsers error", zap.Error(err))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: 0,
			Limit:  100,
		}
		web.Success(w, http.StatusOK, adminUsers, meta)
	}
}

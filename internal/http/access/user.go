package access

import (
	"context"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// UserOnly validates that the request was made by a valid user
//
//go:noinline
func (g *Guard) UserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := strings.TrimSpace(r.Header.Get(APIKeyHeader))
		ctx := r.Context()
		var user *thunderdome.User

		// set only by MCP tool calls made in process for a connected app, a request from outside can't carry it
		if delegated, ok := ctx.Value(web.ContextKeyDelegatedUser).(*thunderdome.User); ok {
			h(w, r.WithContext(WithDelegatedUser(ctx, delegated)))
			return
		}

		if apiKey != "" && g.Options.ExternalAPIEnabled {
			var apiKeyErr error
			user, apiKeyErr = g.APIKeys.GetAPIKeyUser(ctx, apiKey)
			if apiKeyErr != nil {
				web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_APIKEY"))
				return
			}
			// checked on every use, as a key made while the rule was off would otherwise keep working once it is on
			if g.Options.ExternalAPIVerifyRequired && !user.Verified {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_VERIFIED_USER"))
				return
			}
		} else {
			sessionID, cookieErr := g.Cookies.ValidateSessionCookie(w, r)
			if cookieErr != nil && cookieErr.Error() != "COOKIE_NOT_FOUND" {
				web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_USER"))
				return
			}

			if sessionID != "" {
				var userErr error
				user, userErr = g.Sessions.GetSessionUserByID(ctx, sessionID)
				if userErr != nil {
					web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_USER"))
					return
				}
			} else {
				userID, err := g.Cookies.ValidateUserCookie(w, r)
				if err != nil {
					web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_USER"))
					return
				}

				var userErr error
				user, userErr = g.Users.GetGuestUserByID(ctx, userID)
				if userErr != nil {
					web.Failure(w, http.StatusUnauthorized, web.Errorf(web.EINVALID, "INVALID_USER"))
					return
				}
			}
		}

		ctx = context.WithValue(ctx, web.ContextKeyUserID, user.ID)
		ctx = context.WithValue(ctx, web.ContextKeyUserType, user.Type)
		ctx = context.WithValue(ctx, web.ContextKeyAPIKeyAuth, apiKey != "" && g.Options.ExternalAPIEnabled)
		ctx = context.WithValue(ctx, web.ContextKeySSOOrganizationID, user.SSOOrganizationID)

		h(w, r.WithContext(ctx))
	}
}

// SignedInOnly rejects requests made with an API key, for what only the person themselves may do. It goes inside
// userOnly.
//
//go:noinline
func (g *Guard) SignedInOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if apiKey, ok := r.Context().Value(web.ContextKeyAPIKeyAuth).(bool); !ok || apiKey {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "API_KEY_NOT_ALLOWED"))
			return
		}

		h(w, r)
	}
}

// WithDelegatedUser signs a request in as the person an app acts for. Like an API key, it may not do what only the
// person themselves may.
func WithDelegatedUser(ctx context.Context, user *thunderdome.User) context.Context {
	ctx = context.WithValue(ctx, web.ContextKeyDelegatedUser, user)
	ctx = context.WithValue(ctx, web.ContextKeyUserID, user.ID)
	ctx = context.WithValue(ctx, web.ContextKeyUserType, user.Type)
	ctx = context.WithValue(ctx, web.ContextKeyAPIKeyAuth, true)

	return context.WithValue(ctx, web.ContextKeySSOOrganizationID, user.SSOOrganizationID)
}

// EntityUserOnly validates that the request was made by the session user matching the {userId} of the entity (or ADMIN)
//
//go:noinline
func (g *Guard) EntityUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		entityUserID := r.PathValue("userId")
		idErr := validate.Var(entityUserID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if userType != thunderdome.AdminUserType && entityUserID != userID {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "INVALID_USER"))
			return
		}

		h(w, r)
	}
}

// RegisteredUserOnly validates that the request was made by a registered user
//
//go:noinline
func (g *Guard) RegisteredUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userType := r.Context().Value(web.ContextKeyUserType).(string)

		if userType == thunderdome.GuestUserType {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "REGISTERED_USER_ONLY"))
			return
		}

		h(w, r)
	}
}

// AdminOnly middleware checks if the user is an admin, otherwise reject their request
//
//go:noinline
func (g *Guard) AdminOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userType := r.Context().Value(web.ContextKeyUserType).(string)

		if userType != thunderdome.AdminUserType {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_ADMIN"))
			return
		}

		h(w, r)
	}
}

// VerifiedUserOnly validates that the request was made by a verified registered user
//
//go:noinline
func (g *Guard) VerifiedUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		entityUserID := r.PathValue("userId")
		idErr := validate.Var(entityUserID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if userType != thunderdome.AdminUserType && (entityUserID != sessionUserID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "INVALID_USER"))
			return
		}

		entityUser, entityUserErr := g.Users.GetUserByID(ctx, entityUserID)
		if entityUserErr != nil {
			g.Logger.Ctx(ctx).Error(
				"verifiedUserOnly error", zap.Error(entityUserErr), zap.String("entity_user_id", entityUserID),
				zap.String("session_user_id", sessionUserID), zap.String("session_user_type", userType))
			web.Failure(w, http.StatusInternalServerError, entityUserErr)
			return
		}

		if g.Options.ExternalAPIVerifyRequired && !entityUser.Verified {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_VERIFIED_USER"))
			return
		}

		h(w, r)
	}
}

// SubscribedEntityUserOnly validates that the request was made by the subscribed entity user
//
//go:noinline
func (g *Guard) SubscribedEntityUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)
		entityUserID := r.PathValue("userId")
		idErr := validate.Var(entityUserID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		if userType != thunderdome.AdminUserType && (entityUserID != userID) {
			web.Failure(w, http.StatusForbidden, web.Errorf(web.EINVALID, "INVALID_USER"))
			return
		}

		if !g.Options.SubscriptionsEnabled {
			h(w, r)
			return
		}

		// admins can bypass active subscriber functions
		if userType != thunderdome.AdminUserType {
			subscriberErr := g.Subscriptions.CheckActiveSubscriber(ctx, entityUserID)
			if subscriberErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_SUBSCRIBED_USER"))
				return
			}
		}

		h(w, r)
	}
}

// SubscribedUserOnly validates that the request was made by a subscribed user
//
//go:noinline
func (g *Guard) SubscribedUserOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID := ctx.Value(web.ContextKeyUserID).(string)
		userType := ctx.Value(web.ContextKeyUserType).(string)

		if !g.Options.SubscriptionsEnabled {
			h(w, r)
			return
		}

		// admins can bypass active subscriber functions
		if userType != thunderdome.AdminUserType {
			subscriberErr := g.Subscriptions.CheckActiveSubscriber(ctx, userID)
			if subscriberErr != nil {
				web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_SUBSCRIBED_USER"))
				return
			}
		}

		h(w, r)
	}
}

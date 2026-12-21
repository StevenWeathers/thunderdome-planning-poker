package adminapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"

	"go.uber.org/zap"
)

type subscriptionRequestBody struct {
	UserID         string    `json:"user_id"`
	TeamID         string    `json:"team_id"`
	OrganizationID string    `json:"organization_id"`
	CustomerID     string    `json:"customer_id"`
	SubscriptionID string    `json:"subscription_id"`
	Type           string    `json:"type" enums:"user, team, organization" validate:"required,oneof=user organization team"`
	Active         bool      `json:"active"`
	Expires        time.Time `json:"expires"`
} //	@name	http.subscriptionRequestBody

// handleSubscriptionGetByID gets a subscription
//
//	@Summary		Get Subscription
//	@Description	Get a subscription
//	@Tags			subscription
//	@Produce		json
//	@Param			subscriptionId	path	string	true	"the subscription ID"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Subscription}
//	@Success		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/subscriptions/{subscriptionId} [get]
func (s *Service) handleSubscriptionGetByID() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		id := r.PathValue("subscriptionId")
		idErr := validate.Var(id, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		sub, err := s.SubscriptionDataSvc.GetSubscriptionByID(ctx, id)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleGetTeamByUser error", zap.Error(err), zap.String("subscription_id", id),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, sub, nil)
	}
}

func validateSubscriptionFilter(filter thunderdome.SubscriptionFilter) error {
	statuses := "omitempty,oneof=" + strings.Join([]string{
		thunderdome.SubscriptionStatusActive, thunderdome.SubscriptionStatusExpiring,
		thunderdome.SubscriptionStatusExpired, thunderdome.SubscriptionStatusInactive,
	}, " ")
	types := "omitempty,oneof=" + strings.Join([]string{
		thunderdome.SubscriptionTypeUser, thunderdome.SubscriptionTypeTeam, thunderdome.SubscriptionTypeOrganization,
	}, " ")

	return errors.Join(
		validate.Var(filter.Status, statuses),
		validate.Var(filter.Type, types),
		validate.Var(filter.UserID, "omitempty,uuid"),
		validate.Var(filter.TeamID, "omitempty,uuid"),
		validate.Var(filter.OrganizationID, "omitempty,uuid"),
	)
}

// handleGetSubscriptions gets a list of subscriptions
//
//	@Summary		Get Subscriptions
//	@Description	get list of subscriptions
//	@Tags			subscription
//	@Produce		json
//	@Param			limit			query	int		false	"Max number of results to return"
//	@Param			offset			query	int		false	"Starting point to return rows from, should be multiplied by limit or 0"
//	@Param			status			query	string	false	"active (including expiring), expiring (within 30 days), expired or inactive"	Enums(active, expiring, expired, inactive)
//	@Param			type			query	string	false	"Subscription type"																Enums(user, team, organization)
//	@Param			userId			query	string	false	"Only those bought by the user"
//	@Param			teamId			query	string	false	"Only those of the team or of the organization covering it"
//	@Param			organizationId	query	string	false	"Only those of the organization"
//	@Success		200				object	http.standardJsonResponse{data=[]thunderdome.Subscription}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/subscriptions [get]
func (s *Service) handleGetSubscriptions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		limit, offset := web.LimitOffset(r)

		query := r.URL.Query()
		filter := thunderdome.SubscriptionFilter{
			Status:         query.Get("status"),
			Type:           query.Get("type"),
			UserID:         query.Get("userId"),
			TeamID:         query.Get("teamId"),
			OrganizationID: query.Get("organizationId"),
		}
		if err := validateSubscriptionFilter(filter); err != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "INVALID_SUBSCRIPTION_QUERY"))
			return
		}

		subscriptions, count, err := s.SubscriptionDataSvc.GetSubscriptions(ctx, filter, limit, offset)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetSubscriptions error", zap.Error(err),
				zap.Int("limit", limit), zap.Int("offset", offset),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		meta := &web.Pagination{
			Count:  count,
			Offset: offset,
			Limit:  limit,
		}

		web.Success(w, http.StatusOK, subscriptions, meta)
	}
}

// handleSubscriptionCreate creates a new subscription
//
//	@Summary		Create Subscription
//	@Description	Creates a subscription. Guests can't own one, their user_id is refused
//	@Tags			subscription
//	@Produce		json
//	@Param			subscription	body	subscriptionRequestBody	true	"new subscription object"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Subscription}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/subscriptions [post]
func (s *Service) handleSubscriptionCreate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)
		var sub = subscriptionRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &sub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		subscription, err := s.SubscriptionDataSvc.CreateSubscription(ctx, thunderdome.Subscription{
			UserID:         sub.UserID,
			TeamID:         sub.TeamID,
			OrganizationID: sub.OrganizationID,
			CustomerID:     sub.CustomerID,
			SubscriptionID: sub.SubscriptionID,
			Type:           sub.Type,
			Expires:        sub.Expires,
		})
		if errors.Is(err, thunderdome.ErrSubscriptionUserNotRegistered) {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, err.Error()))
			return
		}
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSubscriptionCreate error", zap.Error(err),
				zap.String("sub_user_id", sub.UserID),
				zap.String("sub_customer_id", sub.CustomerID),
				zap.String("sub_subscription_id", sub.SubscriptionID),
				zap.String("sub_type", sub.Type),
				zap.Time("sub_expires", sub.Expires),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, subscription, nil)
	}
}

// handleSubscriptionUpdate updates a subscription
//
//	@Summary		Update Subscription
//	@Description	Updates a Subscription. The owner doesn't change, and a guest's user_id is refused unless they are it
//	@Tags			subscription
//	@Produce		json
//	@Param			subscriptionId	path	string					true	"the subscription ID to update"
//	@Param			subscription	body	subscriptionRequestBody	true	"subscription object to update"
//	@Success		200				object	http.standardJsonResponse{data=thunderdome.Subscription}
//	@Failure		400				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/subscriptions/{subscriptionId} [put]
func (s *Service) handleSubscriptionUpdate() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		subscriptionID := r.PathValue("subscriptionId")
		idErr := validate.Var(subscriptionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		var sub = subscriptionRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &sub)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		inputErr := validate.Struct(sub)
		if inputErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, inputErr.Error()))
			return
		}

		if ownerErr := s.checkSubscriptionOwner(ctx, subscriptionID, sub.UserID); ownerErr != nil {
			if errors.Is(ownerErr, thunderdome.ErrSubscriptionUserNotRegistered) {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, ownerErr.Error()))
				return
			}
			s.Logger.Ctx(ctx).Error("handleSubscriptionUpdate checkSubscriptionOwner error",
				zap.Error(ownerErr), zap.String("subscription_id", subscriptionID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, ownerErr)
			return
		}

		subscription, err := s.SubscriptionDataSvc.UpdateSubscription(ctx, subscriptionID, thunderdome.Subscription{
			UserID:         sub.UserID,
			TeamID:         sub.TeamID,
			OrganizationID: sub.OrganizationID,
			CustomerID:     sub.CustomerID,
			SubscriptionID: sub.SubscriptionID,
			Active:         sub.Active,
			Type:           sub.Type,
			Expires:        sub.Expires,
		})
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSubscriptionUpdate error",
				zap.Error(err), zap.String("subscription_id", subscriptionID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, subscription, nil)
	}
}

// checkSubscriptionOwner refuses a guest named as the owner in an update. The current owner passes, so a
// subscription a guest owned before that was refused can still be edited.
func (s *Service) checkSubscriptionOwner(ctx context.Context, subscriptionID string, userID string) error {
	if userID == "" {
		return nil
	}

	existing, err := s.SubscriptionDataSvc.GetSubscriptionByID(ctx, subscriptionID)
	if err != nil {
		return err
	}
	if strings.EqualFold(existing.UserID, userID) {
		return nil
	}

	user, err := s.UserDataSvc.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Type == thunderdome.GuestUserType {
		return thunderdome.ErrSubscriptionUserNotRegistered
	}

	return nil
}

// handleSubscriptionDelete handles deleting a subscription
//
//	@Summary		Delete Subscription
//	@Description	Deletes a Subscription
//	@Tags			subscription
//	@Produce		json
//	@Param			subscriptionId	path	string	true	"the subscription ID to delete"
//	@Success		200				object	http.standardJsonResponse{}
//	@Failure		500				object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/subscriptions/{subscriptionId} [delete]
func (s *Service) handleSubscriptionDelete() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		sessionUserID := ctx.Value(web.ContextKeyUserID).(string)

		subscriptionID := r.PathValue("subscriptionId")
		idErr := validate.Var(subscriptionID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		err := s.SubscriptionDataSvc.DeleteSubscription(ctx, subscriptionID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleSubscriptionDelete error", zap.Error(err),
				zap.String("subscription_id", subscriptionID),
				zap.String("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, nil, nil)
	}
}

// handleGetEntityUserActiveSubs gets a list of active subscriptions for the entity user
//
//	@Summary		Get Entity User Active Subscriptions
//	@Description	get list of active entity user subscriptions
//	@Tags			subscription
//	@Param			userId	path	string	true	"the entity user ID"
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=[]thunderdome.Subscription}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/subscriptions [get]
func (s *Service) handleGetEntityUserActiveSubs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		entityUserID := r.PathValue("userId")
		idErr := validate.Var(entityUserID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}

		subscriptions, err := s.SubscriptionDataSvc.GetActiveSubscriptionsByUserID(ctx, entityUserID)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleGetSubscriptions error", zap.Error(err),
				zap.String("entity_user_id", entityUserID),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, subscriptions, nil)
	}
}

type subscriptionAssociateRequestBody struct {
	TeamID         string `json:"team_id"`
	OrganizationID string `json:"organization_id"`
} //	@name	http.subscriptionAssociateRequestBody

// handleEntityUserUpdateSubscription updates an entity users subscription association
//
//	@Summary		Update Entity User Subscriptions
//	@Description	get list of active entity user subscriptions
//	@Tags			subscription
//	@Param			userId			path	string								true	"the entity user ID"
//	@Param			subscriptionId	path	string								true	"the subscription ID to update"
//	@Param			subscription	body	subscriptionAssociateRequestBody	true	"update subscription association object"
//	@Produce		json
//	@Success		200	object	http.standardJsonResponse{data=[]thunderdome.Subscription}
//	@Failure		500	object	http.standardJsonResponse{}
//	@Security		ApiKeyAuth
//	@Router			/users/{userId}/subscriptions/{subscriptionId} [patch]
func (s *Service) handleEntityUserUpdateSubscription() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		sessionUserID, _ := ctx.Value(web.ContextKeyUserID).(*string)
		entityUserID := r.PathValue("userId")
		idErr := validate.Var(entityUserID, "required,uuid")
		if idErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, idErr.Error()))
			return
		}
		subscriptionID := r.PathValue("subscriptionId")
		sidErr := validate.Var(subscriptionID, "required,uuid")
		if sidErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, sidErr.Error()))
			return
		}

		var sar = subscriptionAssociateRequestBody{}
		body, bodyErr := io.ReadAll(r.Body)
		if bodyErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, bodyErr.Error()))
			return
		}

		jsonErr := json.Unmarshal(body, &sar)
		if jsonErr != nil {
			web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, jsonErr.Error()))
			return
		}

		sub, err := s.SubscriptionDataSvc.GetSubscriptionByID(ctx, subscriptionID)
		if err != nil {
			s.Logger.Ctx(ctx).Error(
				"handleEntityUserUpdateSubscription GetSubscriptionByID error", zap.Error(err),
				zap.String("subscription_id", subscriptionID),
				zap.String("entity_user_id", entityUserID),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		// the route only proves the session user is {userId}, not that the subscription or target is theirs
		if sub.UserID != entityUserID {
			web.Failure(w, http.StatusNotFound, web.Errorf(web.ENOTFOUND, "SUBSCRIPTION_NOT_FOUND"))
			return
		}

		if sub.Type == "team" {
			if sar.TeamID == "" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "MISSING REQUIRED team_id FIELD"))
				return
			} else {
				roles, rolesErr := s.TeamDataSvc.TeamUserRolesByUserID(ctx, entityUserID, sar.TeamID)
				if rolesErr != nil || roles.AssociationLevel == "NONE" {
					web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "REQUIRES_TEAM_USER"))
					return
				}
				sub.TeamID = sar.TeamID
			}
		}

		if sub.Type == "organization" {
			if sar.OrganizationID == "" {
				web.Failure(w, http.StatusBadRequest, web.Errorf(web.EINVALID, "MISSING REQUIRED organization_id FIELD"))
				return
			} else {
				if _, roleErr := s.OrganizationDataSvc.OrganizationUserRole(ctx, entityUserID, sar.OrganizationID); roleErr != nil {
					web.Failure(w, http.StatusForbidden, web.Errorf(web.EUNAUTHORIZED, "ORGANIZATION_USER_REQUIRED"))
					return
				}
				sub.OrganizationID = sar.OrganizationID
			}
		}

		subscription, err := s.SubscriptionDataSvc.UpdateSubscription(ctx, sub.ID, sub)
		if err != nil {
			s.Logger.Ctx(ctx).Error("handleEntityUserUpdateSubscription error", zap.Error(err),
				zap.String("subscription_id", subscriptionID),
				zap.String("entity_user_id", entityUserID),
				zap.Stringp("session_user_id", sessionUserID))
			web.Failure(w, http.StatusInternalServerError, err)
			return
		}

		web.Success(w, http.StatusOK, subscription, nil)
	}
}

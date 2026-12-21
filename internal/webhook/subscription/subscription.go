// Package subscription provides stripe subscription webhook functionality
package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/product"

	"go.uber.org/zap"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/webhook"
)

// Config holds the configuration for the subscription service
type Config struct {
	AccountSecret string
	WebhookSecret string
}

// DataSvc is the interface for the subscription data service
type DataSvc interface {
	GetSubscriptionBySubscriptionID(ctx context.Context, subscriptionID string) (thunderdome.Subscription, error)
	CreateSubscription(ctx context.Context, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
	UpdateSubscription(ctx context.Context, subscriptionID string, subscription thunderdome.Subscription) (thunderdome.Subscription, error)
}

// UserDataSvc is the interface for the user data service
type UserDataSvc interface {
	GetUserByID(ctx context.Context, userID string) (*thunderdome.User, error)
}

// EmailService is the interface for the email service
type EmailService interface {
	SendUserSubscriptionActive(userName string, userEmail string, subscriptionType string,
		subscriptionID string) error
	SendUserSubscriptionDeactivated(userName string, userEmail string, subscriptionType string,
		subscriptionID string) error
}

// Service is the subscription service
type Service struct {
	config      Config
	logger      *otelzap.Logger
	dataSvc     DataSvc
	emailSvc    EmailService
	userDataSvc UserDataSvc
}

// New creates a new subscription service
func New(
	config Config,
	logger *otelzap.Logger,
	dataSvc DataSvc,
	emailSvc EmailService,
	userDataSvc UserDataSvc,
) *Service {
	// The library needs to be configured with your account's secret key.
	// Ensure the key is kept out of any version control system you might be using.
	stripe.Key = config.AccountSecret
	return &Service{
		logger:      logger,
		config:      config,
		dataSvc:     dataSvc,
		emailSvc:    emailSvc,
		userDataSvc: userDataSvc,
	}
}

// HandleWebhook handles the stripe subscription webhook
func (s *Service) HandleWebhook() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		const MaxBodyBytes = int64(65536)
		ctx := req.Context()
		logger := s.logger.Ctx(ctx)
		logger.Info("Stripe webhook request received")
		req.Body = http.MaxBytesReader(w, req.Body, MaxBodyBytes)
		payload, err := io.ReadAll(req.Body)
		if err != nil {
			logger.Error(fmt.Sprintf("Error reading request body: %v", err), zap.String("payload", string(payload)))
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		// Pass the request body and Stripe-Signature header to ConstructEvent, along with the webhook signing key.
		event, err := webhook.ConstructEvent(payload, req.Header.Get("Stripe-Signature"), s.config.WebhookSecret)
		if err != nil {
			logger.Error(fmt.Sprintf("Error verifying webhook signature: %v", err), zap.String("eventId", event.ID))
			w.WriteHeader(http.StatusBadRequest) // Return a 400 error on a bad signature
			return
		}

		// Unmarshal the event data into an appropriate struct depending on its Type
		logger.Info(fmt.Sprintf("Processing Stripe webhook event type: %s", event.Type), zap.String("eventId", event.ID))
		switch event.Type {
		case "checkout.session.completed":
			var c stripe.CheckoutSession
			err = json.Unmarshal(event.Data.Raw, &c)
			if err != nil {
				logger.Error("Error getting checkout session from event", zap.String("eventId", event.ID))
				w.WriteHeader(http.StatusBadRequest) // Return a 400 error on a bad signature
				return
			}

			sessionParams := stripe.CheckoutSessionParams{}
			sessionParams.AddExpand("subscription")
			cs, err := session.Get(c.ID, &sessionParams)
			if err != nil {
				logger.Error("Error getting session from event", zap.String("eventId", event.ID),
					zap.String("sessionId", cs.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if cs.Subscription == nil {
				logger.Error("Error getting subscription from event", zap.String("eventId", event.ID),
					zap.String("sessionId", cs.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			// check and see if we've already handled the subscription checkout complete event before
			_, subExistsErr := s.dataSvc.GetSubscriptionBySubscriptionID(ctx, cs.Subscription.ID)
			if subExistsErr == nil {
				logger.Info(fmt.Sprintf("Subscription %s checkout already processed, skipping.", cs.Subscription.ID),
					zap.String("eventId", event.ID))
				return
			}

			if cs.Subscription.Items == nil || cs.Subscription.Items.Data == nil || len(cs.Subscription.Items.Data) < 1 {
				logger.Error("Error getting subscription item from event", zap.String("eventId", event.ID),
					zap.String("sessionId", cs.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if cs.Subscription.Items.Data[0].Plan == nil {
				logger.Error("Error getting subscription item plan from event", zap.String("eventId", event.ID),
					zap.String("sessionId", cs.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if cs.Subscription.Items.Data[0].Plan.Product == nil {
				logger.Error("Error getting subscription item plan product from event", zap.String("eventId", event.ID),
					zap.String("sessionId", cs.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			productId := cs.Subscription.Items.Data[0].Plan.Product.ID
			p, productErr := product.Get(productId, nil)
			if productErr != nil || p == nil {
				logger.Error("Error getting product from event", zap.String("eventId", event.ID),
					zap.String("productId", productId))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			subType, ok := p.Metadata["plan_type"]
			if !ok {
				logger.Error("Error getting product type from event", zap.String("eventId", event.ID),
					zap.String("productId", productId))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			expires := time.Unix(cs.Subscription.CurrentPeriodEnd, 0)

			sub := thunderdome.Subscription{
				UserID:         cs.ClientReferenceID,
				CustomerID:     cs.Customer.ID,
				SubscriptionID: cs.Subscription.ID,
				Type:           subType,
				Expires:        expires,
			}

			_, err = s.dataSvc.CreateSubscription(ctx, sub)
			if err != nil {
				message := fmt.Sprintf("Error creating subscription: %v", err)
				// the payment is taken, failing has Stripe retry, which succeeds if the guest registers with email and
				// password meanwhile. Signing in another way makes a new user, so that one needs creating by hand
				if errors.Is(err, thunderdome.ErrSubscriptionUserNotRegistered) {
					message = "Paid subscription not created for a guest or unknown user. Stripe will retry; " +
						"if that doesn't succeed, create it for the registered user with these IDs"
				}
				logger.Error(message,
					zap.String("eventId", event.ID),
					zap.String("subUserId", sub.UserID),
					zap.String("subCustomerId", sub.CustomerID),
					zap.String("subId", sub.SubscriptionID),
					zap.String("subType", sub.Type),
					zap.Time("subExpires", sub.Expires),
				)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			go func(ctx context.Context) {
				user, userErr := s.userDataSvc.GetUserByID(ctx, sub.UserID)
				if userErr != nil {
					logger.Error(fmt.Sprintf("error getting user to send subscription active email: %v", userErr),
						zap.String("eventId", event.ID))
					return
				}
				emailErr := s.emailSvc.SendUserSubscriptionActive(user.Name, user.Email, sub.Type,
					sub.SubscriptionID)
				if emailErr != nil {
					logger.Error(fmt.Sprintf("error sending subscription active email: %v", emailErr),
						zap.String("eventId", event.ID))
				}
			}(context.WithoutCancel(ctx))
		case "customer.subscription.updated":
			var sub stripe.Subscription
			err := json.Unmarshal(event.Data.Raw, &sub)
			if err != nil {
				logger.Error("Error getting subscription from event", zap.String("eventId", event.ID))
				w.WriteHeader(http.StatusBadRequest) // Return a 400 error on a bad signature
				return
			}

			subscription, err := s.dataSvc.GetSubscriptionBySubscriptionID(ctx, sub.ID)
			if err != nil {
				if sub.Status == stripe.SubscriptionStatusIncomplete || sub.Status == stripe.SubscriptionStatusIncompleteExpired {
					logger.Info(
						fmt.Sprintf("Skipping subscription update for untracked incomplete subscription %s", sub.ID),
						zap.String("eventId", event.ID),
						zap.String("subscriptionStatus", string(sub.Status)),
					)
					break
				}
				logger.Error(fmt.Sprintf("Error getting subscription id %s subscription: %v", sub.ID, err), zap.String("eventId", event.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			subscription.Expires = time.Unix(sub.CurrentPeriodEnd, 0)
			subscriptionStatusChanged := false
			stripeStatusIsActive := sub.Status == "active"
			if subscription.Active != stripeStatusIsActive {
				subscriptionStatusChanged = true
				subscription.Active = stripeStatusIsActive
			}
			//subscription.Type = "user" // @TODO - get subtype from update metadata and update if different

			_, err = s.dataSvc.UpdateSubscription(ctx, subscription.ID, subscription)
			if err != nil {
				logger.Error(fmt.Sprintf("Error creating subscription: %v", err), zap.String("eventId", event.ID))
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if subscriptionStatusChanged {
				if !subscription.Active {
					go func(ctx context.Context) {
						user, userErr := s.userDataSvc.GetUserByID(ctx, subscription.UserID)
						if userErr != nil {
							logger.Error(fmt.Sprintf("error getting user to send subscription deactivated email: %v", userErr),
								zap.String("eventId", event.ID))
							return
						}
						emailErr := s.emailSvc.SendUserSubscriptionDeactivated(user.Name, user.Email, subscription.Type,
							subscription.SubscriptionID)
						if emailErr != nil {
							logger.Error(fmt.Sprintf("error sending subscription deactivated email: %v", emailErr),
								zap.String("eventId", event.ID))
						}
					}(context.WithoutCancel(ctx))
				} else {
					go func(ctx context.Context) {
						user, userErr := s.userDataSvc.GetUserByID(ctx, subscription.UserID)
						if userErr != nil {
							logger.Error(fmt.Sprintf("error getting user to send subscription active email: %v", userErr),
								zap.String("eventId", event.ID))
							return
						}
						emailErr := s.emailSvc.SendUserSubscriptionActive(user.Name, user.Email, subscription.Type,
							subscription.SubscriptionID)
						if emailErr != nil {
							logger.Error(fmt.Sprintf("error sending subscription activate email: %v", emailErr),
								zap.String("eventId", event.ID))
						}
					}(context.WithoutCancel(ctx))
				}
			}
		default:
			logger.Error(fmt.Sprintf("Unhandled Stripe webhook event type: %s", event.Type), zap.String("eventId", event.ID))
		}

		logger.Info(fmt.Sprintf("Successfully processed Stripe webhook event type: %s", event.Type), zap.String("eventId", event.ID))

		w.WriteHeader(http.StatusOK)
	}
}

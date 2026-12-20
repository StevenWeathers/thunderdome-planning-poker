// Package storyboardapi holds the REST handlers of storyboards, their templates and color legends. The websocket service
// of a storyboard's live session is internal/http/storyboard.
package storyboardapi

import (
	"net/netip"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	AttachmentMaxBytes           int64
	FeaturePoker                 bool
	FeatureStoryboardAttachments bool
	FeatureStoryboardPublicLinks bool
	ProjectAttachmentsMaxBytes   int64
	RequireTeams                 bool
	SubscriptionsEnabled         bool
	TrustedProxies               []netip.Prefix
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger
	// BaseURL is the address of the app, path prefix included
	BaseURL string
	// ShareLimiter bounds the public reads of shared storyboards, by client address, see NewShareLimiter
	ShareLimiter *ratelimit.Limiter

	StoryboardDataSvc          StoryboardDataSvc
	StoryboardTemplateDataSvc  StoryboardTemplateDataSvc
	ColorLegendTemplateDataSvc ColorLegendTemplateDataSvc
	PokerDataSvc               PokerDataSvc
	TeamDataSvc                TeamDataSvc
	ProjectDataSvc             ProjectDataSvc
	SubscriptionDataSvc        SubscriptionDataSvc
}

// NewShareLimiter builds the limit on reading shared storyboards
func NewShareLimiter() *ratelimit.Limiter {
	return ratelimit.New(sharedStoryboardLimit, sharedStoryboardWindow)
}

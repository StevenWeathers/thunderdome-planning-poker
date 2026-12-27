// Package feedbackapi holds the REST handlers of feedback portals.
package feedbackapi

import (
	"net/netip"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	TrustedProxies       []netip.Prefix
	FeedbackGuard        FeedbackGuardConfig
	FeedbackRequireLogin bool
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	FeedbackDataSvc FeedbackDataSvc
	Cookie          Cookie
	AuthDataSvc     AuthDataSvc
	WorkItemDataSvc WorkItemDataSvc
	// PostLimiter, VoteLimiter, ReadLimiter, ImageLimiter and VoterLimiter bound what the public sends to feedback
	// portals
	PostLimiter  *ratelimit.Limiter
	VoteLimiter  *ratelimit.Limiter
	ReadLimiter  *ratelimit.Limiter
	ImageLimiter *ratelimit.Limiter
	VoterLimiter *ratelimit.Limiter
	// Duplicates remembers what clients posted
	Duplicates *DuplicateGuard
	// WorkItems makes work items of posts
	WorkItems func() *workitems.Service
}

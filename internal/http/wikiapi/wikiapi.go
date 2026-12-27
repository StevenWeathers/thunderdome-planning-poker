// Package wikiapi holds the REST handlers of wikis, of every owner: pages, their sharing, review, questions, webhooks,
// imports and exports, and publishing to other tools. Writing a page together is internal/http/wikilive.
package wikiapi

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/embed"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/ratelimit"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	AttachmentMaxBytes         int64
	FeaturePoker               bool
	FeatureProject             bool
	FeatureProjectAttachments  bool
	FeatureProjectImageUploads bool
	FeatureProjectWebhooks     bool
	FeatureRetro               bool
	FeatureStoryboard          bool
	FeatureWiki                bool
	FeatureWikiPublicLinks     bool
	PathPrefix                 string
	ProjectAttachmentsMaxBytes int64
	SubscriptionsEnabled       bool
	// WikiEmbeds is what pages may embed, nothing when it is nil
	WikiEmbeds *embed.Policy
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	WikiDataSvc         WikiDataSvc
	IntegrationSvc      IntegrationSvc
	OrganizationDataSvc OrganizationDataSvc
	TeamDataSvc         TeamDataSvc
	ProjectDataSvc      ProjectDataSvc
	RetroDataSvc        RetroDataSvc
	WorkItemDataSvc     WorkItemDataSvc
	SubscriptionDataSvc SubscriptionDataSvc

	// Attachments lists what retros have attached, of the kinds the instance has turned on
	Attachments     AttachmentLister
	AttachmentKinds []string

	// Live relays what people writing a page together type, nil when there is no live editing
	Live LiveSvc
	// ExportLimiter bounds how often a wiki is exported as a site
	ExportLimiter *ratelimit.Limiter
	// ProjectImagesLimit is the most a project's images may take up together
	ProjectImagesLimit func(ctx context.Context, projectID string) (int64, error)
}

// AttachmentLister lists what a session has attached
type AttachmentLister interface {
	List(ctx context.Context, session thunderdome.AttachmentSession, viewer thunderdome.AttachmentViewer,
	) (*thunderdome.SessionAttachmentList, error)
}

// isReadRequest is access.IsReadRequest, for where a local variable is named access
var isReadRequest = access.IsReadRequest

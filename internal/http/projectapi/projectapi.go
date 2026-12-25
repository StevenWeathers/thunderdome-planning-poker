// Package projectapi holds the REST handlers of projects, sprints, releases and roadmaps.
package projectapi

import (
	"context"
	"net/http"
	"net/netip"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/orgapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/storyboardapi"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/workitems"
)

var validate = validator.New()

// Config is the settings the handlers follow, see the fields of the same names in internal/http
type Config struct {
	FeaturePoker               bool
	FeatureRetro               bool
	FeatureProjectWebhooks     bool
	FeatureProjectImageUploads bool
	FeatureStoryboard          bool
	AllowCsvImport             bool
	AllowJiraImport            bool
	FeatureProject             bool
	SubscriptionsEnabled       bool
	FeatureDiagramPublicLinks  bool
	// TrustedProxies are those whose forwarded client addresses are believed
	TrustedProxies []netip.Prefix
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Config *Config
	Logger *otelzap.Logger

	DiagramDataSvc         DiagramDataSvc
	WorkItemDataSvc        WorkItemDataSvc
	CatalogDataSvc         CatalogDataSvc
	PersonaTemplateDataSvc PersonaTemplateDataSvc
	StoryboardDataSvc      StoryboardDataSvc
	ProjectDataSvc         ProjectDataSvc
	PokerDataSvc           PokerDataSvc
	RetroTemplateDataSvc   RetroTemplateDataSvc
	RetroDataSvc           RetroDataSvc
	OrganizationDataSvc    OrganizationDataSvc
	TeamDataSvc            TeamDataSvc
	UserDataSvc            UserDataSvc
	Email                  Email
	IntegrationSvc         IntegrationSvc
	NotificationDataSvc    NotificationDataSvc
	RoadmapDataSvc         RoadmapDataSvc
	ScopeFeatureDataSvc    ScopeFeatureDataSvc
	// Live tells those looking at a project when it changes
	Live        Broadcaster
	DiagramLive DiagramReloader
	// ShareLimiters bound the public reads of shared diagrams, see NewSharedDiagramLimiters
	ShareLimiters *SharedDiagramLimiters
	// Drags holds the work items people are in the middle of dragging
	Drags DragLocks
	// InviteByCode lets only those holding a valid invite of the kind through
	InviteByCode func(kind string, strict bool, h http.HandlerFunc) http.HandlerFunc
	// OwnInvites is who may list and reject a user's pending invites
	OwnInvites func(http.HandlerFunc) http.HandlerFunc
	// WorkItemURL is the address of a work item's page
	WorkItemURL func(projectID string, itemID string) string
	// DisconnectFormerTeamMembers ends the live connections of those no longer in a team
	DisconnectFormerTeamMembers func(ctx context.Context)
	// OrgAPI, StoryboardAPI and WorkItems are the handlers these share work with
	OrgAPI        func() *orgapi.Service
	StoryboardAPI func() *storyboardapi.Service
	WorkItems     func() *workitems.Service
}

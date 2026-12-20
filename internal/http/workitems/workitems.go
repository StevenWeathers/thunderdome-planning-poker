// Package workitems holds the REST handlers of work items and what hangs off them: their lookups, workflows, custom
// fields, links, comments, attachments and the issues and code tied to them.
package workitems

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/projectlive"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/web"
)

var validate = validator.New()

// Broadcaster tells those looking at a project that it changed
type Broadcaster interface {
	Publish(projectID string, actorID string, change projectlive.Change)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard  *access.Guard
	Logger *otelzap.Logger

	PathPrefix                 string
	SubscriptionsEnabled       bool
	StoryImageImportEnabled    bool
	AttachmentsEnabled         bool
	ProjectAttachmentsMaxBytes int64
	AttachmentMaxBytes         int64

	WorkItemDataSvc     WorkItemDataSvc
	IntegrationSvc      IntegrationSvc
	OrganizationDataSvc OrganizationDataSvc
	ProjectDataSvc      ProjectDataSvc
	TeamDataSvc         TeamDataSvc
	// ProjectLive is nil where nobody is told of changes
	ProjectLive Broadcaster
}

func (s *Service) failures() failure.Reporter { return failure.Reporter{Logger: s.Logger} }

// validIDs checks that the named path values are IDs, answering the request when one isn't
func (s *Service) validIDs(w http.ResponseWriter, r *http.Request, names ...string) bool {
	_, ok := web.PathIDs(w, r, names...)

	return ok
}

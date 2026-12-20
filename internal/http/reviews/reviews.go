// Package reviews holds the REST handlers of how people are doing and growing: review cycles and templates,
// competencies, growth plans, one on ones and private feedback.
package reviews

import (
	"context"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/access"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/http/failure"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

var validate = validator.New()

// Projects finds the project a peer review is run for
type Projects interface {
	GetProjectByID(ctx context.Context, projectID string) (*thunderdome.Project, error)
}

// Teams tells what a team is subscribed to
type Teams interface {
	TeamIsSubscribed(ctx context.Context, teamID string) (bool, error)
}

// Organizations tells what an organization is subscribed to
type Organizations interface {
	OrganizationIsSubscribed(ctx context.Context, orgID string) (bool, error)
}

// Service serves the handlers
type Service struct {
	// Guard checks who may make each request
	Guard                *access.Guard
	Logger               *otelzap.Logger
	SubscriptionsEnabled bool
	ProjectsEnabled      bool
	// OrgStructureEnabled allows only organizations that use their structure
	OrgStructureEnabled    func(http.HandlerFunc) http.HandlerFunc
	ReviewCycleDataSvc     ReviewCycleDataSvc
	ReviewTemplateDataSvc  ReviewTemplateDataSvc
	CompetencyDataSvc      CompetencyDataSvc
	GrowthDataSvc          GrowthDataSvc
	OneOnOneDataSvc        OneOnOneDataSvc
	PrivateFeedbackDataSvc PrivateFeedbackDataSvc
	ProjectDataSvc         Projects
	TeamDataSvc            Teams
	OrganizationDataSvc    Organizations
}

// RegisterRoutes adds the routes of everything here
func (s *Service) RegisterRoutes(router *http.ServeMux, prefix string) {
	s.registerPrivateFeedbackRoutes(router, prefix)
	s.registerReviewTemplateRoutes(router, prefix)
	s.registerReviewCycleRoutes(router, prefix)
	s.registerOneOnOneRoutes(router, prefix)
	s.registerCompetencyRoutes(router, prefix)
	s.registerGrowthRoutes(router, prefix)
}

func (s *Service) failures() failure.Reporter { return failure.Reporter{Logger: s.Logger} }

package thunderdome

import (
	"errors"
	"slices"
)

// The features an organization, department or team can hide. Hiding is presentation only: navigation, dashboard
// cards, create buttons and landing sections go away, while the data and the API for them stay as they were.
// Shoutouts and private feedback are the exceptions. Hidden shoutouts are kept but no longer served or taken there, and
// hidden private feedback can no longer be sent or asked for there, though what was sent stays with those it was between.
const (
	ScopeFeaturePoker            = "poker"
	ScopeFeatureRetro            = "retro"
	ScopeFeatureSprintReview     = "sprintReview"
	ScopeFeatureStoryboard       = "storyboard"
	ScopeFeatureCheckin          = "checkin"
	ScopeFeatureHealthCheck      = "healthCheck"
	ScopeFeatureWorkingAgreement = "workingAgreement"
	ScopeFeatureDirectory        = "directory"
	ScopeFeatureAvailability     = "availability"
	ScopeFeatureRoadmaps         = "roadmaps"
	ScopeFeatureServices         = "services"
	ScopeFeatureInitiatives      = "initiatives"
	ScopeFeatureObjectives       = "objectives"
	ScopeFeatureWiki             = "wiki"
	ScopeFeatureProjects         = "projects"
	ScopeFeatureShoutouts        = "shoutouts"
	ScopeFeaturePrivateFeedback  = "privateFeedback"
	ScopeFeatureReviews          = "reviews"
	ScopeFeatureCompanyValues    = "companyValues"
	ScopeFeatureGoals            = "goals"
	ScopeFeatureOneOnOnes        = "oneOnOnes"
	ScopeFeatureCompetencies     = "competencies"
	ScopeFeatureGrowth           = "growth"
	ScopeFeatureSketchboards     = "sketchboards"
	ScopeFeatureDiagrams         = "diagrams"
	ScopeFeatureRisks            = "risks"
)

// ScopeFeatures are all the features that can be hidden, in the order they are listed
var ScopeFeatures = []string{
	ScopeFeaturePoker, ScopeFeatureRetro, ScopeFeatureSprintReview, ScopeFeatureStoryboard, ScopeFeatureCheckin, ScopeFeatureHealthCheck,
	ScopeFeatureWorkingAgreement, ScopeFeatureDirectory, ScopeFeatureAvailability, ScopeFeatureRoadmaps,
	ScopeFeatureServices, ScopeFeatureInitiatives, ScopeFeatureObjectives, ScopeFeatureWiki, ScopeFeatureProjects,
	ScopeFeatureShoutouts, ScopeFeaturePrivateFeedback, ScopeFeatureReviews,
	ScopeFeatureCompanyValues, ScopeFeatureGoals,
	ScopeFeatureOneOnOnes,
	ScopeFeatureCompetencies,
	ScopeFeatureGrowth,
	ScopeFeatureSketchboards,
	ScopeFeatureDiagrams,
	ScopeFeatureRisks,
}

// ErrScopeFeatureInvalid is returned when a feature to hide is not one that can be
var ErrScopeFeatureInvalid = errors.New("SCOPE_FEATURE_INVALID")

// ScopeFeatureKind is what hides features
type ScopeFeatureKind string

const (
	ScopeFeatureOrganization ScopeFeatureKind = "organization"
	ScopeFeatureDepartment   ScopeFeatureKind = "department"
	ScopeFeatureTeam         ScopeFeatureKind = "team"
	// ReviewScopeProject is what a project's peer review is run by, beside organizations, departments and teams
	ReviewScopeProject ScopeFeatureKind = "project"
)

// ScopeFeatureSettings is which features an organization, department or team has hidden
type ScopeFeatureSettings struct {
	// Hidden are the features hidden by this level itself
	Hidden []string `json:"hidden"`
	// Inherited are those hidden by its organization or department, which it can't show again
	Inherited []string `json:"inherited"`
}

// Normalize checks the features and puts them in the order they are listed, without repeats
func (s *ScopeFeatureSettings) Normalize() error {
	if s.Hidden == nil {
		return ErrScopeFeatureInvalid
	}
	for _, feature := range s.Hidden {
		if !slices.Contains(ScopeFeatures, feature) {
			return ErrScopeFeatureInvalid
		}
	}

	hidden := make([]string, 0, len(s.Hidden))
	for _, feature := range ScopeFeatures {
		if slices.Contains(s.Hidden, feature) {
			hidden = append(hidden, feature)
		}
	}
	s.Hidden = hidden

	return nil
}

package thunderdome

import (
	"errors"
	"slices"
)

// The features of a project its admins can turn off. This only hides them, the API for them keeps working.
const (
	ProjectFeatureBoard        = "board"
	ProjectFeatureBacklog      = "backlog"
	ProjectFeatureSprints      = "sprints"
	ProjectFeatureReleases     = "releases"
	ProjectFeatureTimeline     = "timeline"
	ProjectFeatureRoadmaps     = "roadmaps"
	ProjectFeatureReports      = "reports"
	ProjectFeatureTimeTracking = "timeTracking"
	ProjectFeaturePoker        = "poker"
	ProjectFeatureRetros       = "retros"
	ProjectFeatureStoryboards  = "storyboards"
	ProjectFeatureWiki         = "wiki"
	ProjectFeatureTraceability = "traceability"
	ProjectFeatureIncidents    = "incidents"
	ProjectFeatureServices     = "services"
	ProjectFeatureFeedback     = "feedback"
	ProjectFeatureDependencies = "dependencies"
)

var projectFeatures = []string{
	ProjectFeatureBoard, ProjectFeatureBacklog, ProjectFeatureSprints, ProjectFeatureReleases, ProjectFeatureTimeline,
	ProjectFeatureRoadmaps, ProjectFeatureReports, ProjectFeatureTimeTracking, ProjectFeaturePoker,
	ProjectFeatureRetros, ProjectFeatureStoryboards, ProjectFeatureWiki,
	ProjectFeatureTraceability, ProjectFeatureIncidents, ProjectFeatureServices, ProjectFeatureFeedback,
	ProjectFeatureDependencies,
}

// projectFeatureParents are the features that can't be on without another: sprints are planned from the backlog, and
// traceability and incidents were pages of the reports before they could be turned off on their own
var projectFeatureParents = map[string]string{
	ProjectFeatureSprints:      ProjectFeatureBacklog,
	ProjectFeatureTraceability: ProjectFeatureReports,
	ProjectFeatureIncidents:    ProjectFeatureReports,
}

var ErrProjectFeatureInvalid = errors.New("PROJECT_FEATURE_INVALID")

// ProjectFeatures is which features a project has turned off
type ProjectFeatures struct {
	Disabled []string `json:"disabled"`
}

// Normalize checks the features and puts them in a settled order. Turning a feature off turns off those that need it,
// such as sprints without the backlog.
func (f *ProjectFeatures) Normalize() error {
	if f.Disabled == nil {
		return ErrProjectFeatureInvalid
	}
	for _, feature := range f.Disabled {
		if !slices.Contains(projectFeatures, feature) {
			return ErrProjectFeatureInvalid
		}
	}
	off := func(feature string) bool {
		return slices.Contains(f.Disabled, feature) ||
			slices.Contains(f.Disabled, projectFeatureParents[feature])
	}

	disabled := make([]string, 0, len(f.Disabled)+1)
	for _, feature := range projectFeatures {
		if off(feature) {
			disabled = append(disabled, feature)
		}
	}
	f.Disabled = disabled

	return nil
}

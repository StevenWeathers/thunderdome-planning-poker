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
	// ProjectFeatureSprintReviews is the project's Sprint Reviews
	ProjectFeatureSprintReviews = "sprintReviews"
	ProjectFeatureWiki          = "wiki"
	ProjectFeatureTraceability  = "traceability"
	ProjectFeatureIncidents     = "incidents"
	ProjectFeatureServices      = "services"
	ProjectFeatureFeedback      = "feedback"
	ProjectFeatureDependencies  = "dependencies"
	ProjectFeatureDiagrams      = "diagrams"
	ProjectFeatureSketchboards  = "sketchboards"
	ProjectFeatureRisks         = "risks"
	// ProjectFeatureCycles calls sprints cycles, and is off unless a project asks for it
	ProjectFeatureCycles = "cycles"
	// ProjectFeatureCooldown leaves a gap after each sprint, and is off unless a project asks for it
	ProjectFeatureCooldown = "cooldown"
	// ProjectFeaturePitches offers pitches and betting, and is off unless a project asks for it
	ProjectFeaturePitches = "pitches"
	// ProjectFeatureHillCharts shows how far along work is on a hill chart, and is off unless a project asks for it
	ProjectFeatureHillCharts = "hillCharts"
	// ProjectFeatureTests is the project's test cases, plans and runs, and is off unless a project asks for it
	ProjectFeatureTests = "tests"
)

var projectFeatures = []string{
	ProjectFeatureBoard, ProjectFeatureBacklog, ProjectFeatureSprints, ProjectFeatureReleases, ProjectFeatureTimeline,
	ProjectFeatureRoadmaps, ProjectFeatureReports, ProjectFeatureTimeTracking, ProjectFeaturePoker,
	ProjectFeatureRetros, ProjectFeatureSprintReviews, ProjectFeatureStoryboards, ProjectFeatureWiki,
	ProjectFeatureTraceability, ProjectFeatureIncidents, ProjectFeatureServices, ProjectFeatureFeedback,
	ProjectFeatureDependencies, ProjectFeatureDiagrams, ProjectFeatureSketchboards, ProjectFeatureRisks, ProjectFeatureCycles, ProjectFeatureCooldown,
	ProjectFeaturePitches, ProjectFeatureHillCharts, ProjectFeatureTests,
}

// projectFeatureParents are the features that can't be on without another: cycles, cooldown, pitches and hill charts
// are ways of running sprints, and traceability and incidents were pages of the reports before they could be turned off
// on their own
var projectFeatureParents = map[string]string{
	ProjectFeatureCycles:       ProjectFeatureSprints,
	ProjectFeatureCooldown:     ProjectFeatureSprints,
	ProjectFeaturePitches:      ProjectFeatureSprints,
	ProjectFeatureHillCharts:   ProjectFeatureSprints,
	ProjectFeatureTraceability: ProjectFeatureReports,
	ProjectFeatureIncidents:    ProjectFeatureReports,
}

var ErrProjectFeatureInvalid = errors.New("PROJECT_FEATURE_INVALID")

// ProjectFeatures is which features a project has turned off
type ProjectFeatures struct {
	Disabled []string `json:"disabled"`
}

// Normalize checks the features and puts them in a settled order. Turning a feature off turns off those that need it,
// such as cycles without sprints.
func (f *ProjectFeatures) Normalize() error {
	if f.Disabled == nil {
		return ErrProjectFeatureInvalid
	}
	for _, feature := range f.Disabled {
		if !slices.Contains(projectFeatures, feature) {
			return ErrProjectFeatureInvalid
		}
	}
	var off func(feature string) bool
	off = func(feature string) bool {
		parent, needs := projectFeatureParents[feature]

		return slices.Contains(f.Disabled, feature) || (needs && off(parent))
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

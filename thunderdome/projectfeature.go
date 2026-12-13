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
)

var projectFeatures = []string{
	ProjectFeatureBoard, ProjectFeatureBacklog, ProjectFeatureSprints, ProjectFeatureReleases, ProjectFeatureTimeline,
	ProjectFeatureRoadmaps, ProjectFeatureReports, ProjectFeatureTimeTracking, ProjectFeaturePoker,
	ProjectFeatureRetros, ProjectFeatureStoryboards, ProjectFeatureWiki,
}

var ErrProjectFeatureInvalid = errors.New("PROJECT_FEATURE_INVALID")

// ProjectFeatures is which features a project has turned off
type ProjectFeatures struct {
	Disabled []string `json:"disabled"`
}

// Normalize checks the features and puts them in a settled order. Sprints are planned from the backlog, so turning
// the backlog off turns them off too.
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
			(feature == ProjectFeatureSprints && slices.Contains(f.Disabled, ProjectFeatureBacklog))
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

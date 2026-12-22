package thunderdome

import (
	"errors"
	"slices"
)

const (
	// DefaultCycleWeeks is how long a cycle is until a project says otherwise
	DefaultCycleWeeks = 6
	// MaxCycleWeeks is the longest a project's cycles can be
	MaxCycleWeeks = 26
)

// ErrCycleSettingsInvalid is returned when a cycle length is out of range
var ErrCycleSettingsInvalid = errors.New("CYCLE_SETTINGS_INVALID")

// CycleSettings are how a project runs its cycles
type CycleSettings struct {
	// CycleWeeks is how long a cycle is suggested to be when there is none before it
	CycleWeeks int `json:"cycleWeeks"`
}

// ValidCycleWeeks reports whether a project's cycles can be this long
func ValidCycleWeeks(weeks int) bool {
	return weeks >= 1 && weeks <= MaxCycleWeeks
}

// projectOptInFeatures are off unless a project asks for them, unlike the others
var projectOptInFeatures = []string{ProjectFeatureCycles}

// NewProjectDisabledFeatures gets the features a new project starts with turned off, given those it was asked to start
// without and the opt in ones it was asked to start with
func NewProjectDisabledFeatures(disabled []string, enabled []string) []string {
	off := slices.Clone(disabled)
	for _, feature := range projectOptInFeatures {
		if !slices.Contains(enabled, feature) && !slices.Contains(off, feature) {
			off = append(off, feature)
		}
	}
	features := ProjectFeatures{Disabled: off}
	if features.Disabled == nil {
		features.Disabled = []string{}
	}
	// only features this build knows are passed here, so there is nothing to report
	_ = features.Normalize()

	return features.Disabled
}

// OptInFeaturesOn gets the opt in features a list of turned off features leaves on
func OptInFeaturesOn(disabled []string) []string {
	on := make([]string, 0, len(projectOptInFeatures))
	for _, feature := range projectOptInFeatures {
		if !slices.Contains(disabled, feature) {
			on = append(on, feature)
		}
	}

	return on
}

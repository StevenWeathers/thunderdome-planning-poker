package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectFeaturesNormalize(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		want     []string
		err      error
	}{
		{name: "everything on", disabled: []string{}, want: []string{}},
		{name: "orders and drops repeats", disabled: []string{"retros", "board", "retros"},
			want: []string{"board", "retros"}},
		{name: "no backlog means no sprints", disabled: []string{"backlog"}, want: []string{"backlog", "sprints", "cycles", "cooldown", "pitches", "hillCharts"}},
		{name: "sprints can go on their own", disabled: []string{"sprints"}, want: []string{"sprints", "cycles", "cooldown", "pitches", "hillCharts"}},
		{name: "no reports means no traceability or incidents", disabled: []string{"reports"},
			want: []string{"reports", "traceability", "incidents"}},
		{name: "the newer features go on their own", disabled: []string{"dependencies", "feedback", "services"},
			want: []string{"services", "feedback", "dependencies"}},
		{name: "traceability can go without reports", disabled: []string{"traceability"}, want: []string{"traceability"}},
		{name: "unknown feature", disabled: []string{"items"}, err: ErrProjectFeatureInvalid},
		{name: "nothing said", err: ErrProjectFeatureInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			features := ProjectFeatures{Disabled: tt.disabled}

			err := features.Normalize()

			assert.ErrorIs(t, err, tt.err)
			if tt.err == nil {
				assert.Equal(t, tt.want, features.Disabled)
			}
		})
	}
}

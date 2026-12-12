package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoadmapInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input RoadmapInput
		want  RoadmapInput
		err   error
	}{
		{name: "tidies the values", input: RoadmapInput{Name: "  2027   H1 ", Description: " plan "},
			want: RoadmapInput{Name: "2027 H1", Description: "plan"}},
		{name: "needs a name", input: RoadmapInput{Name: "  "}, err: ErrRoadmapInvalid},
		{name: "name too long", input: RoadmapInput{Name: strings.Repeat("a", RoadmapNameMaxLength+1)},
			err: ErrRoadmapInvalid},
		{name: "name at the limit", input: RoadmapInput{Name: strings.Repeat("a", RoadmapNameMaxLength)},
			want: RoadmapInput{Name: strings.Repeat("a", RoadmapNameMaxLength)}},
		{name: "description too long",
			input: RoadmapInput{Name: "a", Description: strings.Repeat("a", RoadmapDescriptionMaxLength+1)},
			err:   ErrRoadmapInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input)
		})
	}
}

func TestRoadmapItemInputValidate(t *testing.T) {
	tests := []struct {
		name  string
		input RoadmapItemInput
		ok    bool
	}{
		{name: "a work item", input: RoadmapItemInput{ItemID: "a"}, ok: true},
		{name: "a release", input: RoadmapItemInput{ReleaseID: "a"}, ok: true},
		{name: "neither", input: RoadmapItemInput{}},
		{name: "both", input: RoadmapItemInput{ItemID: "a", ReleaseID: "b"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.ok {
				assert.NoError(t, tt.input.Validate())
				return
			}
			assert.ErrorIs(t, tt.input.Validate(), ErrRoadmapItemInvalid)
		})
	}
}

func TestRoadmapUpdateInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input RoadmapUpdateInput
		want  RoadmapUpdateInput
		err   error
	}{
		{name: "tidies the note", input: RoadmapUpdateInput{Health: RoadmapHealthAtRisk, Body: " late "},
			want: RoadmapUpdateInput{Health: RoadmapHealthAtRisk, Body: "late"}},
		{name: "the note may be empty", input: RoadmapUpdateInput{Health: RoadmapHealthOnTrack},
			want: RoadmapUpdateInput{Health: RoadmapHealthOnTrack}},
		{name: "needs a known health", input: RoadmapUpdateInput{Health: "fine"}, err: ErrRoadmapUpdateInvalid},
		{name: "note too long",
			input: RoadmapUpdateInput{Health: RoadmapHealthOffTrack, Body: strings.Repeat("a", RoadmapUpdateMaxLength+1)},
			err:   ErrRoadmapUpdateInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input)
		})
	}
}

func TestRoadmapSavedViewInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input RoadmapSavedViewInput
		want  RoadmapSavedViewInput
		err   error
	}{
		{name: "tidies the name and drops empty settings",
			input: RoadmapSavedViewInput{Name: "  My   view ", Settings: map[string]string{"status": " done ", "q": " "}},
			want:  RoadmapSavedViewInput{Name: "My view", Settings: map[string]string{"status": "done"}}},
		{name: "needs a name", input: RoadmapSavedViewInput{Settings: map[string]string{"status": "done"}},
			err: ErrRoadmapViewInvalid},
		{name: "name too long",
			input: RoadmapSavedViewInput{Name: strings.Repeat("a", RoadmapViewNameMaxLength+1),
				Settings: map[string]string{"status": "done"}},
			err: ErrRoadmapViewInvalid},
		{name: "knows only the settings of a roadmap",
			input: RoadmapSavedViewInput{Name: "v", Settings: map[string]string{"other": "x"}},
			err:   ErrRoadmapViewInvalid},
		{name: "value too long",
			input: RoadmapSavedViewInput{Name: "v", Settings: map[string]string{"q": strings.Repeat("a", RoadmapViewValueMaxLength+1)}},
			err:   ErrRoadmapViewInvalid},
		{name: "holds something", input: RoadmapSavedViewInput{Name: "v", Settings: map[string]string{"q": ""}},
			err: ErrRoadmapViewInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input)
		})
	}
}

func TestValidHealth(t *testing.T) {
	for _, health := range []string{
		RoadmapHealthOnTrack, RoadmapHealthAtRisk, RoadmapHealthOffTrack, RoadmapHealthCompleted, RoadmapHealthOnHold,
		RoadmapHealthCancelled,
	} {
		assert.True(t, ValidHealth(health), health)
		assert.NoError(t, (&RoadmapUpdateInput{Health: health}).Normalize(), health)
		assert.NoError(t, (&ProjectUpdateInput{Health: health}).Normalize(), health)
	}
	for _, health := range []string{"", "ON_TRACK", "done", "paused"} {
		assert.False(t, ValidHealth(health), health)
		assert.ErrorIs(t, (&RoadmapUpdateInput{Health: health}).Normalize(), ErrRoadmapUpdateInvalid)
		assert.ErrorIs(t, (&ProjectUpdateInput{Health: health}).Normalize(), ErrProjectUpdateInvalid)
	}
}

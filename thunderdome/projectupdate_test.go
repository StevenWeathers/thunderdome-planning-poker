package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectUpdateInputNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   ProjectUpdateInput
		want    ProjectUpdateInput
		wantErr error
	}{
		{"the note is trimmed", ProjectUpdateInput{Health: RoadmapHealthAtRisk, Body: "  slipping \n"},
			ProjectUpdateInput{Health: RoadmapHealthAtRisk, Body: "slipping"}, nil},
		{"the note may be empty", ProjectUpdateInput{Health: RoadmapHealthOnHold}, ProjectUpdateInput{Health: RoadmapHealthOnHold}, nil},
		{"an unknown health", ProjectUpdateInput{Health: "great"}, ProjectUpdateInput{}, ErrProjectUpdateInvalid},
		{"a note that is too long", ProjectUpdateInput{Health: RoadmapHealthOnTrack, Body: strings.Repeat("a", ProjectUpdateMaxLength+1)},
			ProjectUpdateInput{}, ErrProjectUpdateInvalid},
		{"a note at the limit", ProjectUpdateInput{Health: RoadmapHealthOnTrack, Body: strings.Repeat("é", ProjectUpdateMaxLength)},
			ProjectUpdateInput{Health: RoadmapHealthOnTrack, Body: strings.Repeat("é", ProjectUpdateMaxLength)}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, tt.input)
		})
	}
}

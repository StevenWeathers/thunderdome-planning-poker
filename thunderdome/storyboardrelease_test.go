package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeStoryboardRelease(t *testing.T) {
	tests := []struct {
		name, release, description, date string
		wantName, wantDescription        string
		wantDate                         string
		wantErr                          bool
	}{
		{name: "trims", release: "  MVP ", description: " ship it ", date: " 2027-03-01 ", wantName: "MVP", wantDescription: "ship it", wantDate: "2027-03-01"},
		{name: "description and date are optional", release: "MVP", wantName: "MVP"},
		{name: "name is required", release: "   ", wantErr: true},
		{name: "name at the limit", release: strings.Repeat("é", StoryboardReleaseNameMaxLength), wantName: strings.Repeat("é", StoryboardReleaseNameMaxLength)},
		{name: "name too long", release: strings.Repeat("é", StoryboardReleaseNameMaxLength+1), wantErr: true},
		{name: "description too long", release: "MVP", description: strings.Repeat("a", StoryboardReleaseDescriptionMaxLength+1), wantErr: true},
		{name: "date must be a date", release: "MVP", date: "03/01/2027", wantErr: true},
		{name: "date must exist", release: "MVP", date: "2027-02-30", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, description, date, err := NormalizeStoryboardRelease(tt.release, tt.description, tt.date)
			if tt.wantErr {
				assert.ErrorIs(t, err, ErrStoryboardReleaseInvalid)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantName, name)
			assert.Equal(t, tt.wantDescription, description)
			assert.Equal(t, tt.wantDate, date)
		})
	}
}

package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemViewInputNormalize(t *testing.T) {
	tests := []struct {
		name    string
		input   ItemViewInput
		want    ItemViewInput
		wantErr error
	}{
		{"tidies the name and drops empty filters",
			ItemViewInput{Name: "  My   open  bugs ", Filters: map[string]string{"typeId": " abc ", "label": ""}},
			ItemViewInput{Name: "My open bugs", Filters: map[string]string{"typeId": "abc"}}, nil},
		{"every filter of the list is known",
			ItemViewInput{Name: "all", Filters: map[string]string{"reporterId": "r", "parentId": "p", "flagged": "true"}},
			ItemViewInput{Name: "all", Filters: map[string]string{"reporterId": "r", "parentId": "p", "flagged": "true"}}, nil},
		{"no name", ItemViewInput{Name: "   ", Filters: map[string]string{"label": "x"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a name that is too long",
			ItemViewInput{Name: strings.Repeat("a", ItemViewNameMaxLength+1), Filters: map[string]string{"label": "x"}},
			ItemViewInput{}, ErrItemViewInvalid},
		{"a name at the limit",
			ItemViewInput{Name: strings.Repeat("é", ItemViewNameMaxLength), Filters: map[string]string{"label": "x"}},
			ItemViewInput{Name: strings.Repeat("é", ItemViewNameMaxLength), Filters: map[string]string{"label": "x"}}, nil},
		{"a filter that doesn't exist", ItemViewInput{Name: "a", Filters: map[string]string{"limit": "5"}}, ItemViewInput{}, ErrItemViewInvalid},
		{"a value that is too long",
			ItemViewInput{Name: "a", Filters: map[string]string{"search": strings.Repeat("a", ItemViewValueMaxLength+1)}},
			ItemViewInput{}, ErrItemViewInvalid},
		{"nothing filtered", ItemViewInput{Name: "a", Filters: map[string]string{"label": " "}}, ItemViewInput{}, ErrItemViewInvalid},
		{"no filters", ItemViewInput{Name: "a"}, ItemViewInput{}, ErrItemViewInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			err := input.Normalize()

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, input)
		})
	}
}

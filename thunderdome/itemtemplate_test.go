package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestItemTemplateInputNormalize(t *testing.T) {
	many := make([]string, ItemTemplateMaxSubItems+1)
	for i := range many {
		many[i] = "step"
	}

	tests := []struct {
		name  string
		input ItemTemplateInput
		want  error
		check func(t *testing.T, i ItemTemplateInput)
	}{
		{"a name is enough", ItemTemplateInput{Name: "  Bug  "}, nil, func(t *testing.T, i ItemTemplateInput) {
			assert.Equal(t, "Bug", i.Name)
		}},
		{"no name", ItemTemplateInput{Name: "  "}, ErrItemTemplateInvalid, nil},
		{"a name that is too long", ItemTemplateInput{Name: strings.Repeat("a", ItemTemplateNameMaxLength+1)},
			ErrItemTemplateInvalid, nil},
		{"the space ending a prefix stays", ItemTemplateInput{Name: "a", TitlePrefix: "  Bug: "}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, "Bug: ", i.TitlePrefix) }},
		{"a prefix that is too long", ItemTemplateInput{Name: "a", TitlePrefix: strings.Repeat("a", 51)},
			ErrItemTemplateInvalid, nil},
		{"story points that are too long", ItemTemplateInput{Name: "a", StoryPoints: "123456789"},
			ErrItemTemplateInvalid, nil},
		{"labels are tidied", ItemTemplateInput{Name: "a", Labels: []string{" ui  work ", "UI work", ""}}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, []string{"ui work"}, i.Labels) }},
		{"too many labels", ItemTemplateInput{Name: "a", Labels: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}},
			ErrItemTemplateInvalid, nil},
		{"blank sub-items are dropped", ItemTemplateInput{Name: "a", SubItems: []string{" design ", "", "build"}}, nil,
			func(t *testing.T, i ItemTemplateInput) { assert.Equal(t, []string{"design", "build"}, i.SubItems) }},
		{"too many sub-items", ItemTemplateInput{Name: "a", SubItems: many}, ErrItemTemplateInvalid, nil},
		{"a sub-item title that is too long", ItemTemplateInput{Name: "a", SubItems: []string{strings.Repeat("a", 256)}},
			ErrItemTemplateInvalid, nil},
		{"a description that is too long", ItemTemplateInput{Name: "a", Description: strings.Repeat("a", ItemTemplateDescriptionMaxLength+1)},
			ErrItemTemplateInvalid, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tt.input
			err := input.Normalize()
			assert.ErrorIs(t, err, tt.want)
			if err == nil {
				assert.NotNil(t, input.Labels)
				assert.NotNil(t, input.SubItems)
				if tt.check != nil {
					tt.check(t, input)
				}
			}
		})
	}
}

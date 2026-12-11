package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProjectTemplateInputNormalize(t *testing.T) {
	ids := make([]string, ProjectTemplateMaxItems+1)

	tests := []struct {
		name  string
		input ProjectTemplateInput
		want  error
		saved string
	}{
		{"tidies the name", ProjectTemplateInput{Name: "  Web   app \n"}, nil, "Web app"},
		{"needs a name", ProjectTemplateInput{Name: "  "}, ErrProjectTemplateInvalid, ""},
		{"a name that is too long", ProjectTemplateInput{Name: strings.Repeat("a", ProjectTemplateNameMaxLength+1)},
			ErrProjectTemplateInvalid, ""},
		{"more items than a template holds", ProjectTemplateInput{Name: "a", ItemIDs: ids},
			ErrProjectTemplateTooManyItems, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()

			assert.ErrorIs(t, err, tt.want)
			if tt.want == nil {
				assert.Equal(t, tt.saved, tt.input.Name)
			}
		})
	}
}

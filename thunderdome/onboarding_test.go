package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingTemplateInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input OnboardingTemplateInput
		err   error
	}{
		{"a name and steps", OnboardingTemplateInput{Name: " Day one ", Steps: []*OnboardingTemplateStep{
			{Text: "Read the handbook", Link: "/team/x/wiki/y", DueOffsetDays: 3},
			{Text: "Meet the team", Link: "https://example.com/team"},
		}}, nil},
		{"no steps is fine", OnboardingTemplateInput{Name: "Empty"}, nil},
		{"no name", OnboardingTemplateInput{Name: "  "}, ErrOnboardingInvalid},
		{"a step with no text", OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{{Text: " "}}}, ErrOnboardingInvalid},
		{"a long step", OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{
			{Text: strings.Repeat("a", OnboardingStepTextMaxLength+1)}}}, ErrOnboardingInvalid},
		{"a due date before the start", OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{
			{Text: "a", DueOffsetDays: -1}}}, ErrOnboardingInvalid},
		{"a due date years away", OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{
			{Text: "a", DueOffsetDays: OnboardingMaxDueOffsetDays + 1}}}, ErrOnboardingInvalid},
		{"a script link", OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{
			{Text: "a", Link: "javascript:alert(1)"}}}, ErrOnboardingInvalid},
		{"too many steps", OnboardingTemplateInput{Name: "x", Steps: make([]*OnboardingTemplateStep, OnboardingMaxSteps+1)},
			ErrOnboardingInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err != nil {
				assert.ErrorIs(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, tt.input.Steps)
			ids := map[string]bool{}
			for _, step := range tt.input.Steps {
				assert.NotEmpty(t, step.ID)
				ids[step.ID] = true
			}
			assert.Len(t, ids, len(tt.input.Steps))
		})
	}

	t.Run("keeps the ID of a step already there", func(t *testing.T) {
		const id = "0f8fad5b-d9cb-469f-a165-70867728950e"
		input := OnboardingTemplateInput{Name: "x", Steps: []*OnboardingTemplateStep{{ID: id, Text: "a"}}}
		require.NoError(t, input.Normalize())
		assert.Equal(t, id, input.Steps[0].ID)
	})
}

func TestOnboardingLinkAllowed(t *testing.T) {
	for link, allowed := range map[string]bool{
		"":                          true,
		"https://example.com/a?b=c": true,
		"http://example.com":        true,
		"/team/1/wiki/2":            true,
		"//evil.example.com":        false,
		`/\evil.example.com`:        false,
		"javascript:alert(1)":       false,
		"data:text/html,<b>x</b>":   false,
		"ftp://example.com":         false,
		"example.com/no-scheme":     false,
		"https://":                  false,
		"/" + strings.Repeat("a", OnboardingStepLinkMaxLength): false,
	} {
		assert.Equal(t, allowed, OnboardingLinkAllowed(link), link)
	}
}

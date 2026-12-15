package thunderdome

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefinitionCriterionInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input DefinitionCriterionInput
		err   error
		text  string
	}{
		{"trims", DefinitionCriterionInput{Kind: DefinitionDone, Text: "  tests pass "}, nil, "tests pass"},
		{"ready is a kind", DefinitionCriterionInput{Kind: DefinitionReady, Text: "sized"}, nil, "sized"},
		{"unknown kind", DefinitionCriterionInput{Kind: "other", Text: "x"}, ErrDefinitionInvalid, ""},
		{"blank text", DefinitionCriterionInput{Kind: DefinitionDone, Text: "  "}, ErrDefinitionInvalid, ""},
		{"several lines", DefinitionCriterionInput{Kind: DefinitionDone, Text: "a\nb"}, ErrDefinitionInvalid, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			assert.ErrorIs(t, err, tt.err)
			if tt.err == nil {
				assert.Equal(t, tt.text, tt.input.Text)
			}
		})
	}
}

func TestNormalizeDefinitionRules(t *testing.T) {
	tests := []struct {
		name  string
		rules []*DefinitionRule
		ok    bool
	}{
		{"none", nil, true},
		{"done per status", []*DefinitionRule{{Kind: DefinitionDone, StatusID: "s1", Mode: DefinitionModeWarn}}, true},
		{"ready for sprints", []*DefinitionRule{{Kind: DefinitionReady, StatusID: "ignored", Mode: DefinitionModeBlock}}, true},
		{"done needs a status", []*DefinitionRule{{Kind: DefinitionDone, Mode: DefinitionModeWarn}}, false},
		{"unknown mode", []*DefinitionRule{{Kind: DefinitionReady, Mode: "stop"}}, false},
		{"unknown kind", []*DefinitionRule{{Kind: "x", Mode: DefinitionModeWarn}}, false},
		{"one rule a status", []*DefinitionRule{
			{Kind: DefinitionDone, StatusID: "s1", Mode: DefinitionModeWarn},
			{Kind: DefinitionDone, StatusID: "s1", Mode: DefinitionModeBlock},
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NormalizeDefinitionRules(tt.rules)
			if tt.ok {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrDefinitionInvalid)
			}
		})
	}
}

func TestDefinitionOverride(t *testing.T) {
	assert.False(t, DefinitionOverrideFrom(context.Background()).Allows(DefinitionModeWarn))
	person := WithDefinitionOverride(context.Background(), DefinitionOverride{Acknowledged: true})
	assert.True(t, DefinitionOverrideFrom(person).Allows(DefinitionModeWarn))
	assert.False(t, DefinitionOverrideFrom(person).Allows(DefinitionModeBlock))
	admin := WithDefinitionOverride(context.Background(), DefinitionOverride{Acknowledged: true, Admin: true})
	assert.True(t, DefinitionOverrideFrom(admin).Allows(DefinitionModeBlock))
	unacknowledged := WithDefinitionOverride(context.Background(), DefinitionOverride{Admin: true})
	assert.False(t, DefinitionOverrideFrom(unacknowledged).Allows(DefinitionModeWarn))
}

func TestDefinitionUnmetError(t *testing.T) {
	err := &DefinitionUnmetError{Kind: DefinitionDone, Mode: DefinitionModeBlock, Unticked: 3}
	assert.Equal(t, "ITEM_DEFINITION_UNMET:done:block:3", err.Error())
	assert.ErrorIs(t, err, ErrDefinitionUnmet)
}

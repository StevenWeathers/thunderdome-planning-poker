package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	scoreA = "00000000-0000-0000-0000-00000000000a"
	scoreB = "00000000-0000-0000-0000-00000000000b"
	scoreC = "00000000-0000-0000-0000-00000000000c"
	scoreD = "00000000-0000-0000-0000-00000000000d"
)

func scoringModel(model string, roles ...string) *ScoringModel {
	ids := []string{scoreA, scoreB, scoreC, scoreD}
	m := &ScoringModel{Model: model}
	for i, role := range roles {
		m.Inputs = append(m.Inputs, &ScoringInput{Role: role, FieldID: ids[i], Weight: 1})
	}

	return m
}

func TestScoringModelScore(t *testing.T) {
	moscow := scoringModel(ScoringMoSCoW, ScoringInputPriority)
	moscow.Inputs[0].Options = []string{"Must", "Should", "Could", "Won't"}
	custom := &ScoringModel{Model: ScoringCustom, Inputs: []*ScoringInput{
		{Role: ScoringInputWeighted, FieldID: scoreA, Weight: 2},
		{Role: ScoringInputWeighted, FieldID: scoreB, Weight: -0.5},
	}}

	tests := []struct {
		name   string
		model  *ScoringModel
		values map[string]any
		score  float64
		ok     bool
	}{
		{
			"rice divides reach, impact and confidence by effort",
			scoringModel(ScoringRICE, ScoringInputReach, ScoringInputImpact, ScoringInputConfidence, ScoringInputEffort),
			map[string]any{scoreA: 2000.0, scoreB: 2.0, scoreC: 80.0, scoreD: 4.0}, 800, true,
		},
		{
			"rice without an input has no score",
			scoringModel(ScoringRICE, ScoringInputReach, ScoringInputImpact, ScoringInputConfidence, ScoringInputEffort),
			map[string]any{scoreA: 2000.0, scoreB: 2.0, scoreC: 80.0}, 0, false,
		},
		{
			"rice with no effort has no score",
			scoringModel(ScoringRICE, ScoringInputReach, ScoringInputImpact, ScoringInputConfidence, ScoringInputEffort),
			map[string]any{scoreA: 2000.0, scoreB: 2.0, scoreC: 80.0, scoreD: 0.0}, 0, false,
		},
		{
			"ice multiplies",
			scoringModel(ScoringICE, ScoringInputImpact, ScoringInputConfidence, ScoringInputEase),
			map[string]any{scoreA: 8.0, scoreB: 7.0, scoreC: 5.0}, 280, true,
		},
		{
			"wsjf divides the cost of delay by the job size",
			scoringModel(ScoringWSJF, ScoringInputBusinessValue, ScoringInputTimeCriticality, ScoringInputRiskReduction,
				ScoringInputJobSize),
			map[string]any{scoreA: 8.0, scoreB: 5.0, scoreC: 3.0, scoreD: 3.0}, 5.33, true,
		},
		{
			"wsjf with no job size has no score",
			scoringModel(ScoringWSJF, ScoringInputBusinessValue, ScoringInputTimeCriticality, ScoringInputRiskReduction,
				ScoringInputJobSize),
			map[string]any{scoreA: 8.0, scoreB: 5.0, scoreC: 3.0, scoreD: 0.0}, 0, false,
		},
		{"moscow scores the first choice highest", moscow, map[string]any{scoreA: "Must"}, 4, true},
		{"moscow scores the last choice lowest", moscow, map[string]any{scoreA: "Won't"}, 1, true},
		{"moscow without a choice has no score", moscow, map[string]any{}, 0, false},
		{"moscow with a choice the field dropped has no score", moscow, map[string]any{scoreA: "Later"}, 0, false},
		{"custom adds the weighted fields", custom, map[string]any{scoreA: 10.0, scoreB: 4.0}, 18, true},
		{"custom counts the fields left empty as nothing", custom, map[string]any{scoreA: 10.0}, 20, true},
		{"custom with every field empty has no score", custom, map[string]any{}, 0, false},
		{"a field holding the wrong kind of value is empty", custom, map[string]any{scoreA: "ten"}, 0, false},
		{
			"a score too large to keep is none",
			scoringModel(ScoringICE, ScoringInputImpact, ScoringInputConfidence, ScoringInputEase),
			map[string]any{scoreA: 1e12, scoreB: 1e12, scoreC: 1e12}, 0, false,
		},
		{"a model missing an input has no score", scoringModel(ScoringICE, ScoringInputImpact), map[string]any{scoreA: 1.0}, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score, ok := tt.model.Score(tt.values)
			assert.Equal(t, tt.ok, ok)
			assert.InDelta(t, tt.score, score, 0.001)
		})
	}
}

func TestScoringModelInputNormalize(t *testing.T) {
	tests := []struct {
		name  string
		input ScoringModelInput
		err   error
	}{
		{"an unknown model", ScoringModelInput{Model: "banana"}, ErrScoringInvalid},
		{"a model alone, the fields left to be made", ScoringModelInput{Model: "RICE"}, nil},
		{"a role of the model", ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
			{Role: ScoringInputImpact, FieldID: scoreA},
		}}, nil},
		{"a role of another model", ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
			{Role: ScoringInputReach, FieldID: scoreA},
		}}, ErrScoringInvalid},
		{"a role given twice", ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
			{Role: ScoringInputImpact, FieldID: scoreA}, {Role: ScoringInputImpact, FieldID: scoreB},
		}}, ErrScoringInvalid},
		{"a field read twice", ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
			{Role: ScoringInputImpact, FieldID: scoreA}, {Role: ScoringInputEase, FieldID: scoreA},
		}}, ErrScoringInvalid},
		{"a field that is not an ID", ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
			{Role: ScoringInputImpact, FieldID: "x"},
		}}, ErrScoringInvalid},
		{"a custom model with no fields", ScoringModelInput{Model: ScoringCustom}, ErrScoringInvalid},
		{"a custom model with weights", ScoringModelInput{Model: ScoringCustom, Inputs: []*ScoringInput{
			{FieldID: scoreA, Weight: 3}, {FieldID: scoreB, Weight: -1},
		}}, nil},
		{"a weight past the limit", ScoringModelInput{Model: ScoringCustom, Inputs: []*ScoringInput{
			{FieldID: scoreA, Weight: ScoringWeightLimit + 1},
		}}, ErrScoringInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			if tt.err == nil {
				require.NoError(t, err)
				return
			}
			assert.ErrorIs(t, err, tt.err)
		})
	}
}

func TestScoringModelInputNormalizeSetsWeightsAndRoles(t *testing.T) {
	built := ScoringModelInput{Model: ScoringICE, Inputs: []*ScoringInput{
		{Role: ScoringInputImpact, FieldID: scoreA, Weight: 9},
	}}
	require.NoError(t, built.Normalize())
	assert.InDelta(t, 1, built.Inputs[0].Weight, 0)

	custom := ScoringModelInput{Model: ScoringCustom, Inputs: []*ScoringInput{{Role: "anything", FieldID: scoreA, Weight: 2}}}
	require.NoError(t, custom.Normalize())
	assert.Equal(t, ScoringInputWeighted, custom.Inputs[0].Role)
}

func TestScoringModelComplete(t *testing.T) {
	var none *ScoringModel
	assert.False(t, none.Complete())
	assert.False(t, scoringModel(ScoringICE, ScoringInputImpact).Complete())
	assert.True(t, scoringModel(ScoringICE, ScoringInputImpact, ScoringInputConfidence, ScoringInputEase).Complete())
	assert.False(t, (&ScoringModel{Model: ScoringCustom}).Complete())
}

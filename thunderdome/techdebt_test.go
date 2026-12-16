package thunderdome

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeDebtRating(t *testing.T) {
	tests := []struct {
		name   string
		rating string
		want   string
		err    error
	}{
		{name: "not rated", rating: "", want: ""},
		{name: "kept", rating: "high", want: "high"},
		{name: "case and space ignored", rating: "  Medium ", want: "medium"},
		{name: "unknown", rating: "huge", err: ErrTechDebtInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeDebtRating(tt.rating)
			assert.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestItemInputDebt(t *testing.T) {
	tests := []struct {
		name       string
		input      ItemInput
		wantImpact string
		wantEffort string
		err        error
	}{
		{name: "rated debt keeps its ratings",
			input:      ItemInput{Title: "t", TechDebt: true, DebtImpact: "high", DebtEffort: "Low"},
			wantImpact: "high", wantEffort: "low"},
		{name: "work that isn't debt loses its ratings",
			input: ItemInput{Title: "t", DebtImpact: "high", DebtEffort: "low"}},
		{name: "a bad rating", input: ItemInput{Title: "t", TechDebt: true, DebtImpact: "huge"}, err: ErrItemInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Normalize()
			assert.ErrorIs(t, err, tt.err)
			if tt.err == nil {
				assert.Equal(t, tt.wantImpact, tt.input.DebtImpact)
				assert.Equal(t, tt.wantEffort, tt.input.DebtEffort)
			}
		})
	}
}

func TestItemPatchDebt(t *testing.T) {
	yes, rating := true, "medium"
	input := ItemInput{Title: "t"}
	ItemPatch{TechDebt: &yes, DebtImpact: &rating}.Apply(&input)
	assert.True(t, input.TechDebt)
	assert.Equal(t, "medium", input.DebtImpact)

	ItemPatch{}.Apply(&input)
	assert.True(t, input.TechDebt, "left alone when not sent")
	assert.True(t, ItemBulkChange{TechDebt: &yes}.Edits())
	assert.True(t, ItemBulkChange{DebtEffort: &rating}.Edits())
}

func TestFormAsksForTechDebt(t *testing.T) {
	form := &ItemTemplate{ItemTemplateInput: ItemTemplateInput{
		TypeID: "type", IsForm: true, FormFields: []string{ItemFormFieldTechDebt},
	}}
	input, err := form.ItemInput(ItemFormSubmission{Title: "x", TechDebt: true})
	assert.NoError(t, err)
	assert.True(t, input.TechDebt)

	other := &ItemTemplate{ItemTemplateInput: ItemTemplateInput{TypeID: "type", IsForm: true}}
	input, err = other.ItemInput(ItemFormSubmission{Title: "x", TechDebt: true})
	assert.NoError(t, err)
	assert.False(t, input.TechDebt, "a form that doesn't ask ignores the answer")
}

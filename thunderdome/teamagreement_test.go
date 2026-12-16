package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgreementInputNormalize(t *testing.T) {
	item := func(title string, text string, category string) []*AgreementItem {
		return []*AgreementItem{{Title: title, Text: text, Category: category}}
	}
	tests := []struct {
		name  string
		in    AgreementInput
		valid bool
	}{
		{"nothing agreed", AgreementInput{}, true},
		{"an agreement", AgreementInput{Items: item("Be on time", "", AgreementCategoryMeetings)}, true},
		{"the longest title, counted in characters", AgreementInput{Items: item(strings.Repeat("é", AgreementTitleMax), "", "")}, true},
		{"no title", AgreementInput{Items: item("  ", "text", "")}, false},
		{"title too long", AgreementInput{Items: item(strings.Repeat("a", AgreementTitleMax+1), "", "")}, false},
		{"text too long", AgreementInput{Items: item("a", strings.Repeat("a", AgreementTextMax+1), "")}, false},
		{"unknown category", AgreementInput{Items: item("a", "", "lunch")}, false},
		{"note too long", AgreementInput{Note: strings.Repeat("a", AgreementNoteMax+1)}, false},
		{"too many", AgreementInput{Items: make([]*AgreementItem, AgreementMaxItems+1)}, false},
		{"a missing item", AgreementInput{Items: []*AgreementItem{nil}}, false},
		{"a negative version", AgreementInput{Version: -1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.in.Normalize()
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, ErrAgreementInvalid)
			}
		})
	}

	t.Run("trims, and has other for no category", func(t *testing.T) {
		in := AgreementInput{Note: " why ", Items: item(" Be on time ", " really ", "")}
		require.NoError(t, in.Normalize())
		assert.Equal(t, "why", in.Note)
		assert.Equal(t, AgreementItem{Title: "Be on time", Text: "really", Category: AgreementCategoryOther}, *in.Items[0])
	})
}

func TestAgreementSettingsValidate(t *testing.T) {
	assert.NoError(t, AgreementSettings{ReviewMonths: 3}.Validate())
	assert.NoError(t, AgreementSettings{}.Validate())
	assert.ErrorIs(t, AgreementSettings{ReviewMonths: 5}.Validate(), ErrAgreementInvalid)
}

func TestAgreementChanges(t *testing.T) {
	a := &AgreementItem{ID: "a", Title: "A"}
	b := &AgreementItem{ID: "b", Title: "B"}
	c := &AgreementItem{ID: "c", Title: "C"}
	edited := &AgreementItem{ID: "b", Title: "B", Text: "more"}

	changes := AgreementChanges([]*AgreementItem{a, b}, []*AgreementItem{c, edited})

	require.Len(t, changes, 3)
	assert.Equal(t, AgreementChange{Kind: AgreementChangeAdded, Item: *c}, *changes[0])
	assert.Equal(t, AgreementChange{Kind: AgreementChangeChanged, Item: *edited, Before: b}, *changes[1])
	assert.Equal(t, AgreementChange{Kind: AgreementChangeRemoved, Item: *a}, *changes[2])

	assert.Empty(t, AgreementChanges([]*AgreementItem{a, b}, []*AgreementItem{b, a}), "another order is no change of one")
}

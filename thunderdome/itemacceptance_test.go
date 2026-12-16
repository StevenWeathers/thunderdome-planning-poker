package thunderdome

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestItemAcceptanceCriterionInputNormalize(t *testing.T) {
	t.Run("trims the text and steps", func(t *testing.T) {
		in := ItemAcceptanceCriterionInput{Text: " Works ", Given: " a\r\nb ", When: "", Then: "\tdone "}
		require.NoError(t, in.Normalize())
		assert.Equal(t, ItemAcceptanceCriterionInput{Text: "Works", Given: "a\nb", Then: "done"}, in)
	})

	for name, in := range map[string]ItemAcceptanceCriterionInput{
		"blank":              {Text: " "},
		"more than one line": {Text: "a\nb"},
		"too long":           {Text: strings.Repeat("a", ItemAcceptanceMaxTextLength+1)},
		"a step too long":    {Text: "a", Then: strings.Repeat("a", ItemAcceptanceMaxStepLength+1)},
	} {
		t.Run("fails when "+name, func(t *testing.T) {
			assert.ErrorIs(t, in.Normalize(), ErrAcceptanceCriterionInvalid)
		})
	}
}

func TestNormalizeItemAcceptanceCriteria(t *testing.T) {
	t.Run("drops blank ones", func(t *testing.T) {
		kept, err := NormalizeItemAcceptanceCriteria([]ItemAcceptanceCriterionInput{{Text: "a"}, {Text: " "}, {Text: " b "}})
		require.NoError(t, err)
		assert.Equal(t, []ItemAcceptanceCriterionInput{{Text: "a"}, {Text: "b"}}, kept)
	})

	t.Run("fails past the limit", func(t *testing.T) {
		many := make([]ItemAcceptanceCriterionInput, ItemAcceptanceMaxPerItem+1)
		for i := range many {
			many[i] = ItemAcceptanceCriterionInput{Text: "a"}
		}
		_, err := NormalizeItemAcceptanceCriteria(many)
		assert.ErrorIs(t, err, ErrAcceptanceLimitReached)
	})
}

func TestAcceptanceCriteriaHTML(t *testing.T) {
	assert.Empty(t, AcceptanceCriteriaHTML(nil))

	got := AcceptanceCriteriaHTML([]*ItemAcceptanceCriterion{
		{Text: "Sign in <b>", Given: "a user", Then: "line\none", Met: true},
		{Text: "Sign out"},
	})
	assert.Equal(t, "<ul><li><p>☑ Sign in &lt;b&gt;</p><p><strong>Given</strong> a user</p>"+
		"<p><strong>Then</strong> line<br>one</p></li><li><p>☐ Sign out</p></li></ul>", got)
}

func TestWorkflowRequiresAcceptanceCriteria(t *testing.T) {
	w := &ItemWorkflow{Requirements: []*ItemWorkflowRequirement{{StatusID: "done", Fields: []string{ItemFieldAcceptanceCriteria}}}}
	assert.True(t, w.Requires("done", ItemFieldAcceptanceCriteria))
	assert.False(t, w.Requires("doing", ItemFieldAcceptanceCriteria))
	assert.False(t, w.Requires("done", ItemFieldAssignee))
	// the criteria are checked against the item, so the input alone never lacks them
	assert.Empty(t, w.Missing("done", ItemInput{}))
	require.NoError(t, w.Normalize())
}

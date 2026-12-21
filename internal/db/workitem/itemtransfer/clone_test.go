package itemtransfer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestCloneInput(t *testing.T) {
	parent := "55555555-5555-4555-8555-555555555555"
	source := &thunderdome.Item{
		Title: "Sign in", TypeID: "11111111-1111-4111-8111-111111111111", ParentID: &parent,
		Assignees: []*thunderdome.ItemAssignee{{ID: "22222222-2222-4222-8222-222222222222"}},
	}
	actor := "33333333-3333-4333-8333-333333333333"

	t.Run("takes the fields of the original, as made by who clones it", func(t *testing.T) {
		input, err := CloneInput(source, actor, "  ")

		require.NoError(t, err)
		assert.Equal(t, "Clone of Sign in", input.Title)
		assert.Equal(t, parent, input.ParentID)
		assert.Equal(t, []string{"22222222-2222-4222-8222-222222222222"}, input.AssigneeIDs)
		assert.Equal(t, actor, input.ActorID)
		assert.True(t, input.SkipDefaultAssignee)
	})

	t.Run("uses the title given", func(t *testing.T) {
		input, err := CloneInput(source, actor, " Sign out ")

		require.NoError(t, err)
		assert.Equal(t, "Sign out", input.Title)
	})

	t.Run("clips a title made too long by the prefix", func(t *testing.T) {
		long := *source
		long.Title = strings.Repeat("é", thunderdome.ItemTitleMaxLength)

		input, err := CloneInput(&long, actor, "")

		require.NoError(t, err)
		assert.Equal(t, thunderdome.ItemTitleMaxLength, len([]rune(input.Title)))
	})
}

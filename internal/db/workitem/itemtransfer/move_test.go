package itemtransfer

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func lookup(id, key string, level int) *thunderdome.ItemLookup {
	return &thunderdome.ItemLookup{ID: id, Key: key, Name: key, HierarchyLevel: level}
}

// a story with a sub-task, in a project whose types and statuses the target only partly offers
var (
	moving = []*Item{
		{ID: "story", TypeID: "s-story", StatusID: "s-todo", PriorityID: "s-high"},
		{ID: "sub", ParentID: "story", TypeID: "s-sub", StatusID: "s-todo"},
	}
	source = &thunderdome.ItemLookups{
		Types: []*thunderdome.ItemLookup{lookup("s-story", "story", thunderdome.ItemLevelStandard), lookup("s-sub", "subtask", thunderdome.ItemLevelSubTask)},
		Statuses: []*thunderdome.ItemLookup{
			{ID: "s-todo", Key: "todo", Name: "To do", Category: thunderdome.ItemCategoryToDo},
		},
		Priorities: []*thunderdome.ItemLookup{lookup("s-high", "high", 0)},
	}
	target = &thunderdome.ItemLookups{
		Types:      []*thunderdome.ItemLookup{lookup("t-story", "story", thunderdome.ItemLevelStandard), lookup("t-sub", "subtask", thunderdome.ItemLevelSubTask)},
		Statuses:   []*thunderdome.ItemLookup{lookup("t-doing", "doing", 0)},
		Priorities: []*thunderdome.ItemLookup{},
	}
)

func TestPreview(t *testing.T) {
	preview := Preview(moving, source, target)

	assert.Equal(t, 2, preview.Count)
	require.Len(t, preview.Statuses, 1)
	assert.Equal(t, 2, preview.Statuses[0].Count)
	assert.Empty(t, preview.Statuses[0].SuggestedID)
	require.Len(t, preview.Types, 2)
	assert.Equal(t, "t-story", preview.Types[0].SuggestedID)
	assert.Equal(t, "t-sub", preview.Types[1].SuggestedID)
	require.Len(t, preview.Priorities, 1)
	assert.Equal(t, 1, preview.Priorities[0].Count)
}

func TestPlan(t *testing.T) {
	toDoing := map[string]thunderdome.ItemMoveChoice{"s-todo": {ID: "t-doing"}}
	ids := func(choices []Choice) map[string]string {
		got := map[string]string{}
		for _, c := range choices {
			got[c.SourceID] = c.TargetID
		}
		return got
	}

	t.Run("matches by key, takes the choice and drops an unmatched priority", func(t *testing.T) {
		choices, err := Plan(moving, source, target, thunderdome.ItemMoveMapping{Statuses: toDoing}, false)

		require.NoError(t, err)
		assert.Equal(t, map[string]string{
			"s-story": "t-story", "s-sub": "t-sub", "s-todo": "t-doing", "s-high": "",
		}, ids(choices))
	})

	t.Run("asks for an entry to be made", func(t *testing.T) {
		choices, err := Plan(moving, source, target, thunderdome.ItemMoveMapping{
			Statuses: map[string]thunderdome.ItemMoveChoice{"s-todo": {Create: true}},
		}, true)

		require.NoError(t, err)
		var made []string
		for _, c := range choices {
			if c.Create != nil {
				made = append(made, string(c.Kind)+" "+c.Create.Name)
			}
		}
		assert.Equal(t, []string{"status To do"}, made)
	})

	tests := []struct {
		name    string
		mapping thunderdome.ItemMoveMapping
		create  bool
		want    error
	}{
		{"status without a match or choice", thunderdome.ItemMoveMapping{}, false,
			thunderdome.ErrItemMoveMappingRequired},
		{"making when not allowed", thunderdome.ItemMoveMapping{
			Statuses: map[string]thunderdome.ItemMoveChoice{"s-todo": {Create: true}},
		}, false, thunderdome.ErrItemMoveInvalid},
		{"making a sub-task type", thunderdome.ItemMoveMapping{
			Statuses: toDoing, Types: map[string]thunderdome.ItemMoveChoice{"s-sub": {Create: true}},
		}, true, thunderdome.ErrItemMoveInvalid},
		{"status chosen as none", thunderdome.ItemMoveMapping{
			Statuses: map[string]thunderdome.ItemMoveChoice{"s-todo": {}},
		}, false, thunderdome.ErrItemMoveInvalid},
		{"choice the target doesn't offer", thunderdome.ItemMoveMapping{
			Statuses: map[string]thunderdome.ItemMoveChoice{"s-todo": {ID: "elsewhere"}},
		}, false, thunderdome.ErrItemMoveInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Plan(moving, source, target, tt.mapping, tt.create)

			assert.ErrorIs(t, err, tt.want)
		})
	}
}

func TestCheckLevels(t *testing.T) {
	t.Run("sub-items stay one level under their parent", func(t *testing.T) {
		assert.NoError(t, CheckLevels(moving, target.Types, map[string]string{"s-story": "t-story", "s-sub": "t-sub"}))
	})
	t.Run("sub-item that would sit beside its parent", func(t *testing.T) {
		err := CheckLevels(moving, target.Types, map[string]string{"s-story": "t-story", "s-sub": "t-story"})
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveInvalid)
	})
	t.Run("type the target doesn't have", func(t *testing.T) {
		err := CheckLevels(moving, target.Types, map[string]string{"s-story": "gone"})
		assert.ErrorIs(t, err, thunderdome.ErrItemMoveInvalid)
	})
}

func TestRanks(t *testing.T) {
	ranks, err := Ranks([]*Item{{ID: "second", Rank: "a2"}, {ID: "first", Rank: "a1"}}, "a5")

	require.NoError(t, err)
	assert.Greater(t, ranks["first"], "a5")
	assert.Greater(t, ranks["second"], ranks["first"])
}

func TestImages(t *testing.T) {
	const from = "11111111-1111-4111-8111-111111111111"
	const image = "22222222-2222-4222-8222-222222222222"
	const gone = "33333333-3333-4333-8333-333333333333"
	src := "/api/projects/" + from + "/images/"

	t.Run("points at one copy of each image, leaving what can't be copied", func(t *testing.T) {
		copied := 0
		images := NewImages(from, "to", func(id string) (string, error) {
			if id == gone {
				return "", nil
			}
			copied++
			return "copy", nil
		})

		text, err := images.Rewrite(src + image + " " + src + strings.ToUpper(image) + " " + src + gone)

		require.NoError(t, err)
		assert.Equal(t, "/api/projects/to/images/copy /api/projects/to/images/copy "+src+gone, text)
		assert.Equal(t, 1, copied)
	})

	t.Run("reports a copy that failed", func(t *testing.T) {
		failure := errors.New("no room")
		images := NewImages(from, "to", func(string) (string, error) { return "", failure })

		_, err := images.Rewrite(src + image)

		assert.ErrorIs(t, err, failure)
	})
}

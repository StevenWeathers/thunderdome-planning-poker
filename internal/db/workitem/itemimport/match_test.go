package itemimport

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestNames(t *testing.T) {
	t.Run("joins a name the project has, whatever its case", func(t *testing.T) {
		names := NewNames(map[string]string{"sprint 1": "had"})

		id, ok := names.Find("Sprint 1")
		assert.True(t, ok)
		assert.Equal(t, "had", id)

		reuse, _ := names.Sprint("SPRINT 1", "7")
		assert.Equal(t, "had", reuse)
		reuse, _ = names.Sprint("Sprint 1", "8")
		assert.Equal(t, "had", reuse, "a sprint the project had can be joined again")
	})

	t.Run("tells apart sprints of the other tool that share a name", func(t *testing.T) {
		names := NewNames(map[string]string{})

		reuse, name := names.Sprint("Sprint 1", "7")
		assert.Empty(t, reuse)
		assert.Equal(t, "Sprint 1", name)
		names.Made(name, "made")

		reuse, name = names.Sprint("Sprint 1", "8")
		assert.Empty(t, reuse)
		assert.Equal(t, "Sprint 1 (8)", name)
	})

	t.Run("finds what was made", func(t *testing.T) {
		names := NewNames(map[string]string{})
		names.Made("Version 1", "made")

		id, ok := names.Find("version 1")
		assert.True(t, ok)
		assert.Equal(t, "made", id)
	})
}

func TestFieldValues(t *testing.T) {
	fields := []*thunderdome.CustomField{
		{ID: "points", Type: thunderdome.CustomFieldNumber},
		{ID: "bugs-only", Type: thunderdome.CustomFieldText, TypeIDs: []string{"bug"}},
		{ID: "team", Type: thunderdome.CustomFieldText},
	}
	mapping := thunderdome.ImportMapping{Fields: map[string]string{"Size": "points", "Env": "bugs-only", "Team": "team"}}

	values := FieldValues(fields, "story", mapping, []thunderdome.ImportField{
		{Name: "Size", Value: "not a number"},
		{Name: "Env", Value: "prod"},
		{Name: "Team", Value: "core"},
		{Name: "Unmapped", Value: "x"},
	})

	assert.Equal(t, map[string]any{"team": "core"}, values)
}

package db_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

func TestProjectScoring(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	insert := func(query string, args ...any) string { return insertID(t, d, query, args...) }
	f := newProjectFixture(insert)
	author := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	task := findLookup(lookups.Types, "task").ID

	newItem := func(title string) *thunderdome.Item {
		item, err := items.CreateItem(ctx, project, author, thunderdome.ItemInput{Title: title, TypeID: task})
		require.NoError(t, err)
		return item
	}
	get := func(item *thunderdome.Item) *thunderdome.Item {
		got, err := items.GetItem(ctx, project, item.ID)
		require.NoError(t, err)
		return got
	}
	set := func(item *thunderdome.Item, values map[string]any) {
		_, err := items.SetItemCustomFields(ctx, project, item.ID, author, values)
		require.NoError(t, err)
	}
	fieldByRole := func(model *thunderdome.ScoringModel, role string) string {
		for _, in := range model.Inputs {
			if in.Role == role {
				return in.FieldID
			}
		}
		require.FailNow(t, "no input for "+role)
		return ""
	}
	score := func(item *thunderdome.Item) *float64 { return get(item).Score }

	first, second, third := newItem("first"), newItem("second"), newItem("third")

	t.Run("a project has no model until it sets one", func(t *testing.T) {
		model, err := items.GetProjectScoring(ctx, project)
		require.NoError(t, err)
		assert.Empty(t, model.Model)
		assert.Empty(t, model.Inputs)
		assert.Nil(t, score(first))
	})

	var rice *thunderdome.ScoringModel
	t.Run("RICE makes the fields it reads and scores items that have every input", func(t *testing.T) {
		rice, err = items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringRICE,
			Names: map[string]string{"reach": "Reach", "impact": "Impact", "confidence": "Confidence", "effort": "Effort"},
		})
		require.NoError(t, err)
		require.Len(t, rice.Inputs, 4)

		fields, err := items.GetProjectCustomFields(ctx, project)
		require.NoError(t, err)
		assert.Len(t, fields, 4)

		set(first, map[string]any{
			fieldByRole(rice, "reach"): 1000.0, fieldByRole(rice, "impact"): 2.0,
			fieldByRole(rice, "confidence"): 50.0,
		})
		assert.Nil(t, score(first), "an input is missing")

		set(first, map[string]any{fieldByRole(rice, "effort"): 5.0})
		require.NotNil(t, score(first))
		assert.InDelta(t, 200, *score(first), 0.001)

		set(first, map[string]any{fieldByRole(rice, "effort"): 0.0})
		assert.Nil(t, score(first), "no effort")
		set(first, map[string]any{fieldByRole(rice, "effort"): 5.0})
	})

	t.Run("an item copied from a scored one is scored", func(t *testing.T) {
		clone, err := items.CreateItem(ctx, project, author, thunderdome.ItemInput{
			Title: "created with inputs", TypeID: task,
			CustomFields: map[string]any{
				fieldByRole(rice, "reach"): 10.0, fieldByRole(rice, "impact"): 1.0,
				fieldByRole(rice, "confidence"): 100.0, fieldByRole(rice, "effort"): 1.0,
			},
		})
		require.NoError(t, err)
		require.NotNil(t, get(clone).Score)
		assert.InDelta(t, 10, *get(clone).Score, 0.001)
	})

	t.Run("changing the model scores every item again, sharing the fields it can", func(t *testing.T) {
		ice, err := items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringICE,
			Names: map[string]string{"impact": "Impact", "confidence": "Confidence", "ease": "Ease"},
		})
		require.NoError(t, err)
		assert.Equal(t, fieldByRole(rice, "impact"), fieldByRole(ice, "impact"), "the field of the same name is kept")

		fields, err := items.GetProjectCustomFields(ctx, project)
		require.NoError(t, err)
		assert.Len(t, fields, 5, "only ease is new")

		assert.Nil(t, score(first), "ease is not set")
		set(first, map[string]any{fieldByRole(ice, "ease"): 4.0})
		assert.InDelta(t, 2*50*4, *score(first), 0.001)

		set(second, map[string]any{
			fieldByRole(ice, "impact"): 3.0, fieldByRole(ice, "confidence"): 100.0, fieldByRole(ice, "ease"): 4.0,
		})
		assert.InDelta(t, 1200, *score(second), 0.001)
	})

	t.Run("items are listed, sorted and filtered by score", func(t *testing.T) {
		list := func(filter thunderdome.ItemFilter) []string {
			found, _, err := items.ListItems(ctx, project, filter, 50, 0)
			require.NoError(t, err)
			titles := make([]string, 0, len(found))
			for _, item := range found {
				titles = append(titles, item.Title)
			}
			return titles
		}

		assert.Equal(t, []string{"second", "first"}, list(thunderdome.ItemFilter{Scored: "true", Sort: "score", Descending: true}))
		assert.Equal(t, []string{"first", "second"}, list(thunderdome.ItemFilter{Scored: "true", Sort: "score"}))
		assert.Equal(t, []string{"second"}, list(thunderdome.ItemFilter{MinScore: "500"}))
		assert.ElementsMatch(t, []string{"third", "created with inputs"}, list(thunderdome.ItemFilter{Scored: "false"}))
		// items without a score are last, whichever way the scores go
		all := list(thunderdome.ItemFilter{Sort: "score", Descending: true})
		assert.Equal(t, []string{"second", "first"}, all[:2])
	})

	t.Run("the backlog is ranked by score, the unscored staying behind in their order", func(t *testing.T) {
		ranked, err := items.RankItemsByScore(ctx, project)
		require.NoError(t, err)
		assert.Equal(t, 4, ranked)

		found, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{}, 50, 0)
		require.NoError(t, err)
		titles := make([]string, 0, len(found))
		for _, item := range found {
			titles = append(titles, item.Title)
		}
		assert.Equal(t, []string{"second", "first", "third", "created with inputs"}, titles)
	})

	t.Run("a model that is not whole refuses to rank", func(t *testing.T) {
		require.NoError(t, items.DeleteProjectScoring(ctx, project))
		_, err := items.RankItemsByScore(ctx, project)
		assert.ErrorIs(t, err, thunderdome.ErrScoringInvalid)
	})

	t.Run("a field a model reads can't be deleted", func(t *testing.T) {
		model, err := items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{Model: thunderdome.ScoringICE})
		require.NoError(t, err)

		err = items.DeleteProjectCustomField(ctx, project, fieldByRole(model, "ease"))
		assert.ErrorIs(t, err, thunderdome.ErrScoringFieldInUse)
	})

	t.Run("removing the model clears the scores and keeps the fields", func(t *testing.T) {
		require.NoError(t, items.DeleteProjectScoring(ctx, project))
		assert.Nil(t, score(second))
		model, err := items.GetProjectScoring(ctx, project)
		require.NoError(t, err)
		assert.Empty(t, model.Model)

		fields, err := items.GetProjectCustomFields(ctx, project)
		require.NoError(t, err)
		assert.Len(t, fields, 5)
	})

	t.Run("MoSCoW scores by the order of the choices, and follows them when they change", func(t *testing.T) {
		model, err := items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringMoSCoW, Names: map[string]string{"priority": "MoSCoW"},
			Choices: []string{"Must", "Should", "Could", "Won't"},
		})
		require.NoError(t, err)
		field := fieldByRole(model, "priority")

		set(first, map[string]any{field: "Must"})
		set(second, map[string]any{field: "Could"})
		assert.InDelta(t, 4, *score(first), 0.001)
		assert.InDelta(t, 2, *score(second), 0.001)

		_, err = items.UpdateProjectCustomField(ctx, project, field, thunderdome.CustomFieldInput{
			Name: "MoSCoW", Options: []string{"Must", "Should", "Could"},
		})
		require.NoError(t, err)
		assert.InDelta(t, 3, *score(first), 0.001)
		assert.InDelta(t, 1, *score(second), 0.001)
	})

	t.Run("a custom model weighs number fields", func(t *testing.T) {
		value, err := items.CreateProjectCustomField(ctx, project, thunderdome.CustomFieldInput{
			Name: "Value", Type: thunderdome.CustomFieldNumber,
		})
		require.NoError(t, err)
		risk, err := items.CreateProjectCustomField(ctx, project, thunderdome.CustomFieldInput{
			Name: "Risk", Type: thunderdome.CustomFieldNumber,
		})
		require.NoError(t, err)

		model, err := items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringCustom,
			Inputs: []*thunderdome.ScoringInput{
				{FieldID: value.ID, Weight: 3}, {FieldID: risk.ID, Weight: -1},
			},
		})
		require.NoError(t, err)
		assert.Len(t, model.Inputs, 2)

		set(third, map[string]any{value.ID: 10.0, risk.ID: 4.0})
		assert.InDelta(t, 26, *score(third), 0.001)
	})

	t.Run("fields of the wrong type or another project are refused", func(t *testing.T) {
		text, err := items.CreateProjectCustomField(ctx, project, thunderdome.CustomFieldInput{
			Name: "Notes", Type: thunderdome.CustomFieldText,
		})
		require.NoError(t, err)

		_, err = items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringCustom, Inputs: []*thunderdome.ScoringInput{{FieldID: text.ID, Weight: 1}},
		})
		assert.ErrorIs(t, err, thunderdome.ErrScoringInvalid)

		_, err = items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model:  thunderdome.ScoringCustom,
			Inputs: []*thunderdome.ScoringInput{{FieldID: "00000000-0000-0000-0000-000000000001", Weight: 1}},
		})
		assert.ErrorIs(t, err, thunderdome.ErrScoringInvalid)
	})

	t.Run("a template carries the model to a project made from it", func(t *testing.T) {
		_, err := items.SetProjectScoring(ctx, project, thunderdome.ScoringModelInput{
			Model: thunderdome.ScoringWSJF,
			Names: map[string]string{
				"businessValue": "Business value", "timeCriticality": "Time criticality",
				"riskReduction": "Risk reduction", "jobSize": "Job size",
			},
		})
		require.NoError(t, err)

		template, err := items.CreateProjectTemplate(ctx, project, author, thunderdome.ProjectTemplateInput{Name: "Scored"})
		require.NoError(t, err)
		created := &thunderdome.Project{ProjectKey: "SCRD", Name: "Scored copy", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, created, template.ID, author, true))

		model, err := items.GetProjectScoring(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, thunderdome.ScoringWSJF, model.Model)
		assert.True(t, model.Complete())
		fields, err := items.GetProjectCustomFields(ctx, created.ID)
		require.NoError(t, err)
		assert.Len(t, fields, 4, "only the fields the model reads, as the template carries no others")
	})
}

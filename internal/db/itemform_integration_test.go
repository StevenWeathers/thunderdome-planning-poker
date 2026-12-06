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

func TestItemForms(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	reporter := insertUser(t, d)
	other := insertUser(t, d)
	project := f.teamProject

	lookups, err := items.GetProjectItemLookups(ctx, project)
	require.NoError(t, err)
	var taskType, subtaskType string
	for _, entry := range lookups.Types {
		switch entry.HierarchyLevel {
		case thunderdome.ItemLevelStandard:
			if taskType == "" {
				taskType = entry.ID
			}
		case thunderdome.ItemLevelSubTask:
			if subtaskType == "" {
				subtaskType = entry.ID
			}
		}
	}
	require.NotEmpty(t, taskType)
	priority := lookups.Priorities[len(lookups.Priorities)-1].ID

	input := thunderdome.ItemTemplateInput{
		Name: "Report a bug", TypeID: taskType, TitlePrefix: "Bug: ", Description: "<p>Steps</p>",
		Labels: []string{"bug"}, StoryPoints: "2", SubItems: []string{"Triage"},
		IsForm: true, FormIntro: "Tell us what broke", FormFields: []string{"description", "priority", "labels"},
	}
	require.NoError(t, input.Normalize())
	form, err := items.CreateItemTemplate(ctx, project, input)
	require.NoError(t, err)
	assert.True(t, form.IsForm)
	assert.Equal(t, "Tell us what broke", form.FormIntro)
	assert.Equal(t, []string{"description", "priority", "labels"}, form.FormFields)

	t.Run("a form makes the item it describes, reported by whoever sent it", func(t *testing.T) {
		item, err := items.SubmitItemForm(ctx, project, form.ID, reporter, thunderdome.ItemFormSubmission{
			Title: "Crash", Description: "<p>It broke</p><script>x</script>", PriorityID: priority,
			Labels: []string{"ui"}, StoryPoints: "40",
		})
		require.NoError(t, err)
		assert.Equal(t, "Bug: Crash", item.Title)
		assert.Contains(t, item.Description, "It broke")
		assert.NotContains(t, item.Description, "script")
		require.NotNil(t, item.PriorityID)
		assert.Equal(t, priority, *item.PriorityID)
		assert.ElementsMatch(t, []string{"bug", "ui"}, item.Labels)
		// story points weren't asked for, so the template's stay
		assert.Equal(t, "2", item.StoryPoints)
		require.NotNil(t, item.Reporter)
		assert.Equal(t, reporter, item.Reporter.ID)
		assert.Equal(t, lookups.Statuses[0].ID, item.StatusID)

		if subtaskType != "" {
			children, _, err := items.ListItems(ctx, project, thunderdome.ItemFilter{ParentID: item.ID}, 10, 0)
			require.NoError(t, err)
			require.Len(t, children, 1)
			assert.Equal(t, "Triage", children[0].Title)
		}
	})

	t.Run("a template that isn't a form can't be sent", func(t *testing.T) {
		plain, err := items.CreateItemTemplate(ctx, project, thunderdome.ItemTemplateInput{
			Name: "Plain", TypeID: taskType, Labels: []string{}, SubItems: []string{}, FormFields: []string{},
		})
		require.NoError(t, err)
		_, err = items.SubmitItemForm(ctx, project, plain.ID, reporter, thunderdome.ItemFormSubmission{Title: "a"})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateNotFound)
	})

	t.Run("a form of another project can't be sent here", func(t *testing.T) {
		_, err := items.SubmitItemForm(ctx, f.soloProject, form.ID, reporter, thunderdome.ItemFormSubmission{Title: "a"})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateNotFound)
	})

	t.Run("a priority the project doesn't offer, or no title, makes nothing and isn't counted", func(t *testing.T) {
		_, err := items.SubmitItemForm(ctx, project, form.ID, other, thunderdome.ItemFormSubmission{
			Title: "Bad", PriorityID: "6f1c7e0a-0000-4000-8000-000000000001",
		})
		assert.ErrorIs(t, err, thunderdome.ErrItemPriorityUnavailable)
		_, err = items.SubmitItemForm(ctx, project, form.ID, other, thunderdome.ItemFormSubmission{Title: " "})
		assert.Error(t, err)

		var count int
		require.NoError(t, d.DB.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM thunderdome.project_item_form_submission WHERE user_id = $1`, other).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("a form whose type was deleted makes nothing", func(t *testing.T) {
		gone := input
		gone.Name = "Gone"
		created, err := items.CreateItemTemplate(ctx, project, gone)
		require.NoError(t, err)
		_, err = d.DB.ExecContext(ctx,
			`UPDATE thunderdome.project_item_template SET type_id = NULL WHERE id = $1`, created.ID)
		require.NoError(t, err)
		_, err = items.SubmitItemForm(ctx, project, created.ID, other, thunderdome.ItemFormSubmission{Title: "a"})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateInvalid)
	})

	t.Run("a person may send only so many an hour, and others aren't held back", func(t *testing.T) {
		sender := insertUser(t, d)
		for range thunderdome.ItemFormSubmissionsPerHour {
			_, err := items.SubmitItemForm(ctx, project, form.ID, sender, thunderdome.ItemFormSubmission{Title: "again"})
			require.NoError(t, err)
		}
		_, err := items.SubmitItemForm(ctx, project, form.ID, sender, thunderdome.ItemFormSubmission{Title: "one more"})
		assert.ErrorIs(t, err, thunderdome.ErrItemFormRateLimited)

		_, err = items.SubmitItemForm(ctx, project, form.ID, other, thunderdome.ItemFormSubmission{Title: "fine"})
		assert.NoError(t, err)

		// the hour passes
		_, err = d.DB.ExecContext(ctx,
			`UPDATE thunderdome.project_item_form_submission SET created_at = created_at - INTERVAL '2 hours'
			WHERE user_id = $1`, sender)
		require.NoError(t, err)
		_, err = items.SubmitItemForm(ctx, project, form.ID, sender, thunderdome.ItemFormSubmission{Title: "later"})
		assert.NoError(t, err)
	})

	t.Run("turning a form back into a template keeps no form values", func(t *testing.T) {
		back := input
		back.IsForm = false
		require.NoError(t, back.Normalize())
		updated, err := items.UpdateItemTemplate(ctx, project, form.ID, back)
		require.NoError(t, err)
		assert.False(t, updated.IsForm)
		assert.Empty(t, updated.FormIntro)
		assert.Empty(t, updated.FormFields)
		_, err = items.SubmitItemForm(ctx, project, form.ID, reporter, thunderdome.ItemFormSubmission{Title: "a"})
		assert.ErrorIs(t, err, thunderdome.ErrItemTemplateNotFound)
	})
}

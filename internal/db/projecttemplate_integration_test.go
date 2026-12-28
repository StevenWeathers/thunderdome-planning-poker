package db_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/project"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/db/workitem"
	"github.com/StevenWeathers/thunderdome-planning-poker/internal/sanitize"
	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// A project's setup is saved as a template and starts other projects
func TestProjectTemplates(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	projects := &project.Service{DB: d.DB, Logger: d.Logger}
	items := &workitem.Service{DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy()}
	f := newProjectFixture(func(query string, args ...any) string { return insertID(t, d, query, args...) })
	user := insertUser(t, d)
	_, err := d.DB.Exec(`INSERT INTO thunderdome.team_user (team_id, user_id, role) VALUES ($1, $2, 'MEMBER')`, f.team, user)
	require.NoError(t, err)
	source := f.teamProject
	mine := thunderdome.ItemScope{ProjectID: source}
	count := func(table string) int {
		var n int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM `+table).Scan(&n))

		return n
	}
	team := thunderdome.ItemScope{TeamID: f.team}

	// the setup of the project
	require.NoError(t, projects.SetProjectFeatures(ctx, source, []string{"sprints", "timeline"}))
	review := &thunderdome.ItemLookup{Name: "QA Review", Category: thunderdome.ItemCategoryInProgress}
	require.NoError(t, thunderdome.NormalizeItemLookup(review))
	require.NoError(t, items.CreateItemLookup(ctx, mine, thunderdome.ItemLookupStatus, review))
	lookups, err := items.GetProjectItemLookups(ctx, source)
	require.NoError(t, err)
	epic := findLookup(lookups.Types, "epic").ID
	story := findLookup(lookups.Types, "story").ID
	todo := findLookup(lookups.Statuses, "to-do").ID
	high := findLookup(lookups.Priorities, "high").ID
	require.NoError(t, items.SetItemLookupHidden(ctx, mine, thunderdome.ItemLookupPriority,
		findLookup(lookups.Priorities, "lowest").ID, true))

	workflow := thunderdome.ItemWorkflow{TypeID: story, Transitions: []*thunderdome.ItemWorkflowTransition{
		{FromStatusID: todo, ToStatusID: review.ID},
	}}
	require.NoError(t, workflow.Normalize())
	require.NoError(t, items.SetItemWorkflow(ctx, mine, workflow))

	days := 30
	require.NoError(t, items.SetProjectAutomation(ctx, source, thunderdome.ProjectAutomation{
		ArchiveDoneAfterDays: &days, CloseParentWhenDone: true,
	}))
	require.NoError(t, items.SetBoardLimits(ctx, source, "", thunderdome.BoardLimits{"in_progress": 3, review.ID: 2}))
	require.NoError(t, items.SetBoardSettings(ctx, source, "", thunderdome.BoardSettings{
		ColumnMode: thunderdome.BoardColumnModeStatus,
	}))
	_, err = items.CreateProjectLabel(ctx, source, thunderdome.ProjectLabelInput{Name: "backend", Color: "red"})
	require.NoError(t, err)
	_, err = items.CreateItemTemplate(ctx, source, thunderdome.ItemTemplateInput{
		Name: "Bug report", TypeID: story, PriorityID: high, TitlePrefix: "Bug: ", SubItems: []string{"Reproduce"},
		Labels: []string{},
	})
	require.NoError(t, err)

	// a personal view stays out of the template, and a shared one keeps what fits another project
	_, err = items.CreateItemView(ctx, source, user, true, thunderdome.ItemViewInput{
		Name: "In review", Shared: true,
		Filters: map[string]string{"statusId": review.ID, "assigneeId": user, "label": "backend", "layout": "table"},
	})
	require.NoError(t, err)
	_, err = items.CreateItemView(ctx, source, user, true, thunderdome.ItemViewInput{
		Name: "Mine", Shared: true, Filters: map[string]string{"assigneeId": user},
	})
	require.NoError(t, err)
	_, err = items.CreateItemView(ctx, source, user, true, thunderdome.ItemViewInput{
		Name: "Private", Filters: map[string]string{"label": "backend"},
	})
	require.NoError(t, err)

	newItem := func(projectID string, title string, typeID string, statusID string, parent string) *thunderdome.Item {
		in := thunderdome.ItemInput{
			Title: title, TypeID: typeID, StatusID: statusID, ParentID: parent, PriorityID: high, StoryPoints: "5",
			Labels: []string{"backend"}, ActorID: user,
		}
		if projectID == source {
			in.AssigneeIDs = []string{user}
		}
		require.NoError(t, in.Normalize())
		item, err := items.CreateItem(ctx, projectID, user, in)
		require.NoError(t, err)

		return item
	}
	parent := newItem(source, "Launch", epic, "", "")
	newItem(source, "Sign up", story, review.ID, parent.ID)
	archived := newItem(source, "Old", story, "", "")
	_, err = d.DB.Exec(`UPDATE thunderdome.project_item SET archived_at = NOW() WHERE id = $1`, archived.ID)
	require.NoError(t, err)
	block := true
	require.NoError(t, items.SetBoardSettings(ctx, source, "", thunderdome.BoardSettings{
		ColumnMode: thunderdome.BoardColumnModeStatus, BlockFullColumns: &block,
	}))

	var template *thunderdome.ProjectTemplate
	t.Run("saves the setup as a template of the project's owner", func(t *testing.T) {
		template, err = items.CreateProjectTemplate(ctx, source, user, thunderdome.ProjectTemplateInput{Name: "Web app"})
		require.NoError(t, err)
		assert.Equal(t, 2, template.ItemCount)
		assert.False(t, template.Inherited)

		_, err = items.CreateProjectTemplate(ctx, source, user, thunderdome.ProjectTemplateInput{Name: "web APP"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateExists)

		listed, err := items.ListProjectTemplates(ctx, team)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, template.ID, listed[0].ID)

		other, err := items.ListProjectTemplates(ctx, thunderdome.ItemScope{TeamID: f.soloTeam})
		require.NoError(t, err)
		assert.Empty(t, other)
	})

	var created *thunderdome.Project
	t.Run("starts a project with a copy of it", func(t *testing.T) {
		// later changes to the source don't reach the template
		newItem(source, "Later", story, "", "")
		require.NoError(t, projects.SetProjectFeatures(ctx, source, []string{}))

		created = &thunderdome.Project{ProjectKey: "TPLA", Name: "From template", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, created, template.ID, user, false))
		id := created.ID

		details, err := projects.GetProjectContext(ctx, id, user)
		require.NoError(t, err)
		assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "sprints", "timeline"}, details.DisabledFeatures)

		own, err := items.GetItemLookups(ctx, thunderdome.ItemScope{ProjectID: id})
		require.NoError(t, err)
		copied := findLookup(own.Statuses, "qa-review")
		require.NotNil(t, copied)
		assert.NotEqual(t, review.ID, copied.ID)
		assert.False(t, copied.Inherited)
		assert.True(t, findLookup(own.Priorities, "lowest").Hidden)

		workflows, err := items.GetProjectItemWorkflows(ctx, id)
		require.NoError(t, err)
		require.Len(t, workflows, 1)
		require.Len(t, workflows[0].Transitions, 1)
		assert.Equal(t, copied.ID, workflows[0].Transitions[0].ToStatusID)

		automation, err := items.GetProjectAutomation(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, 30, *automation.ArchiveDoneAfterDays)
		assert.True(t, automation.CloseParentWhenDone)
		assert.Empty(t, automation.DefaultAssigneeID)

		board, err := items.GetBoardSettings(ctx, id, "")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardColumnModeStatus, board.ColumnMode)
		assert.True(t, *board.BlockFullColumns)
		limits, err := items.GetBoardLimits(ctx, id, "")
		require.NoError(t, err)
		assert.Equal(t, thunderdome.BoardLimits{"in_progress": 3, copied.ID: 2}, limits)

		labels, err := items.ListProjectLabels(ctx, id)
		require.NoError(t, err)
		require.Len(t, labels, 1)
		assert.Equal(t, "red", labels[0].Color)

		itemTemplates, err := items.ListItemTemplates(ctx, id)
		require.NoError(t, err)
		require.Len(t, itemTemplates, 1)
		assert.Equal(t, "Bug: ", itemTemplates[0].TitlePrefix)

		views, err := items.ListItemViews(ctx, id, user)
		require.NoError(t, err)
		require.Len(t, views, 1, "personal views and those of people are left out")
		assert.True(t, views[0].Shared)
		assert.Equal(t, map[string]string{"statusId": copied.ID, "label": "backend", "layout": "table"}, views[0].Filters)
	})

	t.Run("copies the sample work items with their hierarchy and none of the people", func(t *testing.T) {
		list, _, err := items.ListItems(ctx, created.ID, thunderdome.ItemFilter{}, 100, 0)
		require.NoError(t, err)
		require.Len(t, list, 2)

		byTitle := map[string]*thunderdome.Item{}
		for _, item := range list {
			byTitle[item.Title] = item
		}
		require.Contains(t, byTitle, "Launch")
		require.Contains(t, byTitle, "Sign up")
		require.NotNil(t, byTitle["Sign up"].ParentID)
		assert.Equal(t, byTitle["Launch"].ID, *byTitle["Sign up"].ParentID)
		assert.Equal(t, "5", byTitle["Sign up"].StoryPoints)
		assert.Equal(t, []string{"backend"}, byTitle["Sign up"].Labels)
		assert.Empty(t, byTitle["Sign up"].Assignees)
		assert.NotEqual(t, byTitle["Launch"].ID, parent.ID)
		assert.Equal(t, "TPLA-1", byTitle["Launch"].ItemKey)
	})

	t.Run("a template of a parent is offered below it, one of a sibling is not", func(t *testing.T) {
		orgTemplate, err := items.CreateProjectTemplate(ctx, f.orgProject, user,
			thunderdome.ProjectTemplateInput{Name: "Org wide"})
		require.NoError(t, err)

		below, err := items.ListProjectTemplates(ctx, team)
		require.NoError(t, err)
		require.Len(t, below, 2)
		for _, listed := range below {
			assert.Equal(t, listed.ID == orgTemplate.ID, listed.Inherited)
		}

		inherited := &thunderdome.Project{ProjectKey: "TPLB", Name: "Inherited", TeamID: &f.team}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, inherited, orgTemplate.ID, user, false))

		solo := &thunderdome.Project{ProjectKey: "TPLC", Name: "Solo", TeamID: &f.soloTeam}
		err = items.CreateProjectFromTemplate(ctx, solo, template.ID, user, false)
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateNotFound)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project WHERE project_key = 'TPLC'`).Scan(&count))
		assert.Zero(t, count)
	})

	t.Run("features asked for win over those of the template", func(t *testing.T) {
		own := &thunderdome.Project{ProjectKey: "TPLD", Name: "Own", TeamID: &f.team, DisabledFeatures: []string{}}
		require.NoError(t, items.CreateProjectFromTemplate(ctx, own, template.ID, user, false))

		details, err := projects.GetProjectContext(ctx, own.ID, user)
		require.NoError(t, err)
		assert.Equal(t, []string{"cooldown", "cycles", "hillCharts", "pitches", "tests"}, details.DisabledFeatures)
	})

	t.Run("an unsubscribed owner can't start from a template unless that is waived", func(t *testing.T) {
		paid := &workitem.Service{
			DB: d.DB, Logger: d.Logger, HTMLSanitizerPolicy: sanitize.RichTextPolicy(), SubscriptionsEnabled: true,
		}

		turned := &thunderdome.Project{ProjectKey: "TPLE", Name: "Unsubscribed", TeamID: &f.team}
		err := paid.CreateProjectFromTemplate(ctx, turned, template.ID, user, false)
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateSubscriptionRequired)
		var count int
		require.NoError(t, d.DB.QueryRow(`SELECT COUNT(*) FROM thunderdome.project WHERE project_key = 'TPLE'`).Scan(&count))
		assert.Zero(t, count)

		waived := &thunderdome.Project{ProjectKey: "TPLF", Name: "Waived", TeamID: &f.team}
		require.NoError(t, paid.CreateProjectFromTemplate(ctx, waived, template.ID, user, true))
	})
	t.Run("a key that is taken leaves no half-built project", func(t *testing.T) {
		before := count("thunderdome.project_item")

		taken := &thunderdome.Project{ProjectKey: "TPLA", Name: "Again", TeamID: &f.team}
		err := items.CreateProjectFromTemplate(ctx, taken, template.ID, user, false)

		assert.Error(t, err)
		assert.Equal(t, before, count("thunderdome.project_item"))
	})

	t.Run("work items to keep are chosen, with their parents, up to what a template holds", func(t *testing.T) {
		list, _, err := items.ListItems(ctx, source, thunderdome.ItemFilter{}, 100, 0)
		require.NoError(t, err)
		var later string
		for _, item := range list {
			if item.Title == "Later" {
				later = item.ID
			}
		}
		kept, err := items.CreateProjectTemplate(ctx, source, user, thunderdome.ProjectTemplateInput{
			Name: "One item", ItemIDs: []string{later},
		})
		require.NoError(t, err)
		assert.Equal(t, 1, kept.ItemCount)

		for i := range thunderdome.ProjectTemplateMaxItems + 1 {
			newItem(f.orgProject, fmt.Sprintf("Item %d", i), story, "", "")
		}
		_, err = items.CreateProjectTemplate(ctx, f.orgProject, user, thunderdome.ProjectTemplateInput{Name: "Too many"})
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateTooManyItems)
	})

	t.Run("the owner renames, replaces and deletes it", func(t *testing.T) {
		renamed, err := items.UpdateProjectTemplate(ctx, team, template.ID, "Web")
		require.NoError(t, err)
		assert.Equal(t, "Web", renamed.Name)

		_, err = items.UpdateProjectTemplate(ctx, thunderdome.ItemScope{TeamID: f.soloTeam}, template.ID, "Hijack")
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateNotFound)

		replaced, err := items.ReplaceProjectTemplate(ctx, source, template.ID, thunderdome.ProjectTemplateInput{})
		require.NoError(t, err)
		assert.Equal(t, 3, replaced.ItemCount)

		_, err = items.ReplaceProjectTemplate(ctx, f.soloProject, template.ID, thunderdome.ProjectTemplateInput{})
		assert.ErrorIs(t, err, thunderdome.ErrProjectTemplateNotFound)

		assert.ErrorIs(t, items.DeleteProjectTemplate(ctx, thunderdome.ItemScope{TeamID: f.soloTeam}, template.ID),
			thunderdome.ErrProjectTemplateNotFound)
		require.NoError(t, items.DeleteProjectTemplate(ctx, team, template.ID))

		// projects made from it are left as they are
		kept, err := projects.GetProjectByID(ctx, created.ID)
		require.NoError(t, err)
		require.NotNil(t, kept)
		assert.Equal(t, "From template", kept.Name)
	})
}
